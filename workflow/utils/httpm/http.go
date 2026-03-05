package httpm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	neturl "net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/tidwall/pretty"
	"github.com/zeromicro/go-zero/core/breaker"
	"github.com/zeromicro/go-zero/core/jsonx"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/timex"

	"github.com/AnOrigami/xy-easy-workflow/workflow/config"
)

const (
	defaultMaxIdleCons        int = 10 // 对所有host的最大空闲链接数量
	defaultMaxIdleConsPerHost int = 10 // 对每个host的最大空闲链接数量
	defaultMaxConnsPerHost    int = 10 // 对每个host的最大链接数量
	defaultIdleConnTimeout    int = 10 // 最大空闲时间
	defaultTimeout            int = 10 // 请求超时时间

	MethodGet  = "GET"
	MethodPost = "POST"
	MethodPut  = "PUT"

	JsonHeader    = "application/json;charset=UTF-8"
	FormUrlHeader = "application/x-www-form-urlencoded"

	programErrStatusCode = 999

	splitChar = " | "
)

var (
	logDetail, disableLog, beautify, collectProm, breakerSwitch = false, false, false, false, false

	maxBodyLen = 2 << 9 // 1kb

	slowThreshold = 1000

	client = CreateHTTPClient(config.HttpConf{
		MaxIdleCons:        defaultMaxIdleCons,
		MaxIdleConsPerHost: defaultMaxIdleConsPerHost,
		MaxConnsPerHost:    defaultMaxConnsPerHost,
		IdleConnTimeout:    defaultIdleConnTimeout,
		Timeout:            defaultTimeout,
	})

	once sync.Once
)

type Response struct {
	Duration time.Duration `json:"duration"`
}

func init() {
	SetLogDetail(false)
	SetMaxBodyLen(0)
}

// CreateHTTPClient
func CreateHTTPClient(c config.HttpConf) *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			// ForceAttemptHTTP2:   true,
			MaxIdleConns:          c.MaxIdleCons,        // 最大空闲连接数
			MaxIdleConnsPerHost:   c.MaxIdleConsPerHost, // 每一个 host 的最大连接数（空闲）
			MaxConnsPerHost:       c.MaxConnsPerHost,    // 每一个 host 的最大连接数
			IdleConnTimeout:       time.Duration(c.IdleConnTimeout) * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
		Timeout: time.Duration(c.Timeout) * time.Second,
	}
}

func GenerateRequest(ctx context.Context, method, url string, reqData any) (request *http.Request, err error) {
	var reqBody string
	if reqData != nil {
		switch reflect.TypeOf(reqData).Kind() {
		case reflect.String:
			reqBody = reqData.(string)

		case reflect.Struct, reflect.Slice, reflect.Array, reflect.Map:
			dataBytes, err := jsonx.Marshal(reqData)
			if err != nil {
				return nil, err
			}

			reqBody = string(dataBytes)
		default:
			return nil, errors.New("无效的数据类型")
		}
	}

	r, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(reqBody))
	if err != nil {
		return nil, err
	}

	return r, nil
}

func Do(ctx context.Context, method, url string, reqData any, option ...Option) (result *Response, err error) {
	start := timex.Now()

	var r *http.Request
	var resp *http.Response
	var reqBody string
	var respBody []byte

	ops := &options{}
	for _, f := range option {
		f(ops)
	}

	// 超时设置
	if ops.timeout > 0 {

		if _, ok := ctx.Deadline(); !ok {
			ctx2, cancelFunc := context.WithTimeout(ctx, ops.timeout)
			defer cancelFunc()

			ctx = ctx2
		}

	}

	logger := logx.WithContext(ctx)

	defer func() {
		// 收集prom指标
		if collectProm {
			promPlugin(method, url, start, resp, ops.labels)
		}

		if disableLog {
			return
		}

		if ops.tmpLogDetailFlag > 0 {
			writeLog(logger, err, reqData, resp, method, url, reqBody, string(respBody), start, ops.tmpLogDetailFlag == 1)
			return
		}

		writeLog(logger, err, reqData, resp, method, url, reqBody, string(respBody), start, logDetail)
	}()

	if reqData != nil {
		switch reflect.TypeOf(reqData).Kind() {
		case reflect.String:
			reqBody = reqData.(string)

		case reflect.Struct, reflect.Slice, reflect.Array, reflect.Map:

			dataBytes, err := jsonx.Marshal(reqData)
			if err != nil {
				return nil, err
			}

			reqBody = string(dataBytes)

			if len(ops.header) > 0 {
				h, ok := ops.header["Content-Type"]
				if ok && h == FormUrlHeader {
					values := neturl.Values{}

					if reflect.TypeOf(reqData).Kind() == reflect.Map {
						m, ok2 := reqData.(map[string]any)
						if !ok2 {
							return nil, errors.New("无效的数据类型")
						}

						for k, v := range m {
							s, ok3 := v.(string)
							if !ok3 {
								return nil, errors.New("无效的数据类型")
							}
							values.Set(k, s)
						}
					}

					if reflect.TypeOf(reqData).Kind() == reflect.Struct {
						value := reflect.ValueOf(reqData)
						typ := reflect.TypeOf(reqData)
						for i := 0; i < value.NumField(); i++ {
							fieldVal := value.Field(i)
							name := typ.Field(i).Name
							values.Set(strings.ToLower(name[:1])+name[1:], fmt.Sprintf("%v", fieldVal))
						}
					}

					if len(values) > 1 {
						reqBody = values.Encode()
					}

				}
			}

		default:
			return nil, errors.New("无效的数据类型")
		}
	}

	// 熔断设置
	if breakerSwitch {
		// 判断流量是否通过
		promise, err := breaker.GetBreaker(ops.breakerName).Allow()
		if err != nil {
			return nil, err
		}

		defer func() {
			if resp == nil || err != nil {
				promise.Reject(fmt.Sprintf("http request error code: %d", programErrStatusCode))
			} else {
				promise.Accept()
			}
		}()

	}

	if ops.request != nil {
		r = ops.request
	} else {
		r, err = http.NewRequestWithContext(ctx, method, url, strings.NewReader(reqBody))
		if err != nil {
			return nil, err
		}
	}

	switch method {
	case MethodGet:
	case MethodPost, MethodPut:
		contentType := JsonHeader
		r.Header.Set("Content-Type", contentType)
	default:
		return nil, errors.New("无效的请求方式")
	}

	// 设置请求头
	if len(ops.header) > 0 {
		for k, v := range ops.header {
			r.Header.Set(k, v)
		}
	}

	if ops.onlyInterfaceDuration {
		start = timex.Now()
	}

	// dumpRequest, err := httputil.DumpRequest(r, true)
	// if err != nil {
	//	return nil, err
	// }
	// logx.Info(string(dumpRequest))

	resp, err = client.Do(r)
	if err != nil {
		return nil, err
	}

	duration := timex.Since(start)
	logger = logger.WithDuration(duration)

	if ops.needDuration {
		result = new(Response)
		result.Duration = duration
	}

	defer resp.Body.Close()

	if !isOkResponse(resp.StatusCode) {
		log.Printf("response status code [%d] is not OK", resp.StatusCode)
		if ops.parseRespBody {
			respBody, err = io.ReadAll(resp.Body)
			if err != nil {
				return nil, err
			}
			return nil, errors.New("")
		}
		return nil, errors.New(fmt.Sprintf("response status code [%d] is not OK", resp.StatusCode))
	}

	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if ops.respData != nil {
		err = jsonx.Unmarshal(respBody, ops.respData)
		if err != nil {
			return nil, err
		}
	}

	return result, nil
}

func writeLog(logger logx.Logger, err error, reqData any, resp *http.Response, method string, url string, reqBody string, respBody string, start time.Duration, tmpLogDetail bool) {
	var statusCode int

	if resp == nil {
		statusCode = programErrStatusCode
		logger = logger.WithDuration(timex.Since(start))
	} else {
		statusCode = resp.StatusCode
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("[HTTP] %d - %s %s", statusCode, method, url))

	if tmpLogDetail {

		if err != nil {
			if len(reqBody) == 0 {
				reqBody = fmt.Sprintf("%#v", reqData)
			}

			if len(respBody) == 0 {
				respBody = err.Error()
			} else {
				respBody = fmt.Sprintf("%s%s", respBody, err.Error())
			}
		}

		if beautify {
			var buf bytes.Buffer
			if err := json.Indent(&buf, []byte(reqBody), "", "  "); err == nil {
				reqBody = string(pretty.Color(pretty.PrettyOptions(buf.Bytes(), pretty.DefaultOptions), nil))
				buf.Reset()
			}
			if err := json.Indent(&buf, []byte(respBody), "", "  "); err == nil {
				respBody = string(pretty.Color(pretty.PrettyOptions(buf.Bytes(), pretty.DefaultOptions), nil))
				buf.Reset()
			}
		}

		if maxBodyLen != 0 && len(reqBody) > maxBodyLen {
			reqBody = fmt.Sprintf("%s...", reqBody[:maxBodyLen])
		}
		if maxBodyLen != 0 && len(respBody) > maxBodyLen {
			respBody = fmt.Sprintf("%s...", respBody[:maxBodyLen])
		}

		if method != MethodGet && len(reqBody) > 0 {
			sb.WriteString(fmt.Sprintf("%s=> %s", splitChar, reqBody))
		}
		sb.WriteString(fmt.Sprintf("%s<= %s", splitChar, respBody))
	}

	if err != nil || !isOkResponse(statusCode) {
		logger.Error(sb.String())
		return
	}

	// 判断慢日志
	// if slowThreshold > 0 && timex.Since(start).Milliseconds() > int64(slowThreshold) {
	//	logger.Slow(sb.String())
	//	return
	// }

	logger.Info(sb.String())
}
