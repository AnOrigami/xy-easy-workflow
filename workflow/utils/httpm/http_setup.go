package httpm

import (
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/threading"

	"github.com/AnOrigami/xy-easy-workflow/workflow/config"
)

func isOkResponse(code int) bool {
	return code == http.StatusOK
}

func SetLogDetail(flag bool) {
	logDetail = flag
}

func SetDisableLogDetail(flag bool) {
	disableLog = flag
}

func SetMaxBodyLen(max int) {
	maxBodyLen = max
}

func SetBeautify(flag bool) {
	beautify = flag
}

func SetHttpConf(httpConf config.HttpConf) {
	client = CreateHTTPClient(httpConf)
}

func SetHttpClient(httpClient *http.Client) {
	client = httpClient
}

func SetBasicAuth(username, password string) map[string]string {
	auth := username + ":" + password
	return map[string]string{"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(auth))}
}

func SetPromConf(conf PromConf) {
	collectProm = conf.Enable
	// 设置默认值
	if len(conf.Host) == 0 {
		conf.Host = "0.0.0.0"
	}
	if conf.Port == 0 {
		conf.Port = 9090
	}
	if len(conf.Path) == 0 {
		conf.Path = "/metrics"
	}
	if collectProm {
		// 启动prom handler
		once.Do(func() {
			threading.GoSafe(func() {
				http.Handle(conf.Path, promhttp.Handler())
				addr := fmt.Sprintf("%s:%d", conf.Host, conf.Port)
				fmt.Println(fmt.Sprintf("Starting prometheus agent at %s", addr))
				if err := http.ListenAndServe(addr, nil); err != nil {
					logx.Error(err)
				}
			})
		})
	}
}

func SetBreaker(flag bool) {
	breakerSwitch = flag
}

func SetSlowThreshold(d int) {
	slowThreshold = d
}
