package httpm

import (
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/zeromicro/go-zero/core/timex"
)

const (
	//_labelServiceName = "service"
	_labelTid    = "tid"
	_labelTName  = "tName"
	_labelHost   = "host"
	_labelPath   = "path"
	_labelMethod = "method"
	_labelCode   = "code"
	_step        = 1
)

var (
	requestTotalSize = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_api_request_total_size",
		Help: "http api request total size",
		//ConstLabels: prometheus.Labels{_labelServiceName: "third-server"},
	}, []string{_labelTid, _labelTName, _labelHost, _labelPath, _labelMethod})

	requestRespCode = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_api_request_resp_code",
		Help: "http api request response code",
		//ConstLabels: prometheus.Labels{_labelServiceName: "third-server"},
	}, []string{_labelTid, _labelTName, _labelHost, _labelPath, _labelMethod, _labelCode})

	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_api_request_duration_ms",
		Help:    "http api request duration ms",
		Buckets: []float64{50, 100, 500, 1000, 5000, 10000},
		//ConstLabels: prometheus.Labels{_labelServiceName: "third-server"},
	}, []string{_labelTid, _labelTName, _labelHost, _labelPath, _labelMethod})
)

type PromConf struct {
	Enable bool   `json:"enable,optional" default:"false"`  // enable
	Host   string `json:"host,optional" default:"0.0.0.0"`  // host
	Port   int    `json:"port,optional" default:"9090"`     // port
	Path   string `json:"path,optional" default:"/metrics"` // path
}

func promPlugin(method, urlStr string, duration time.Duration, resp *http.Response, labels []string) {
	// 解析url
	urlParse, err := url.Parse(urlStr)
	if err != nil {
		return
	}

	var statusCode int

	if resp == nil {
		statusCode = programErrStatusCode
	} else {
		statusCode = resp.StatusCode
	}

	path := urlParse.Path
	host := urlParse.Host

	// Import: 针对路径参数 需要特殊处理
	// 梦翔
	if len(labels) > 0 && labels[0] == "2" {
		path = "/Api/blackcheckbyphone"
	}

	labels = append(labels, host, path, method)
	// 统计请求数
	requestTotalSize.WithLabelValues(labels...).Add(_step)

	// 统计响应时长
	requestDuration.WithLabelValues(labels...).Observe(float64(timex.Since(duration).Milliseconds()))

	labels = append(labels, strconv.Itoa(statusCode))
	// 统计响应代码
	requestRespCode.WithLabelValues(labels...).Add(_step)
}
