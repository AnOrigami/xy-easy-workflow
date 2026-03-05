package httpm

import (
	"net/http"
	"time"
)

type options struct {
	header                map[string]string
	needDuration          bool
	onlyInterfaceDuration bool
	respData              any
	parseRespBody         bool
	tmpLogDetailFlag      uint // 1 - 临时开启 2 - 临时关闭
	request               *http.Request
	labels                []string
	timeout               time.Duration
	breakerName           string
}

type Option func(o *options)

func WithHeader(header map[string]string) Option {
	return func(o *options) {
		o.header = header
	}
}

func WithOnlyInterfaceDuration(flag bool) Option {
	return func(o *options) {
		o.needDuration = flag
	}
}

func WithNeedDuration(flag bool) Option {
	return func(o *options) {
		o.needDuration = flag
	}
}

func WithParseResp(respData any) Option {
	return func(o *options) {
		o.respData = respData
	}
}

func WithParseRespBody(flag bool) Option {
	return func(o *options) {
		o.parseRespBody = flag
	}
}

func WithTmpLogDetail(flag bool) Option {
	return func(o *options) {
		switch flag {
		case true:
			o.tmpLogDetailFlag = 1
		default:
			o.tmpLogDetailFlag = 2
		}
	}
}

func WithRequest(request *http.Request) Option {
	return func(o *options) {
		o.request = request
	}
}

func WithLabels(labels []string) Option {
	return func(o *options) {
		o.labels = labels
	}
}

func WithTimeout(timeout int) Option {
	return func(o *options) {
		o.timeout = time.Duration(timeout) * time.Millisecond
	}
}

func WithBreakerName(name string) Option {
	return func(o *options) {
		o.breakerName = name
	}
}
