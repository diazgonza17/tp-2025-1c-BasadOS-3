package retrier

import (
	"context"
	"encoding/json"
	"log/slog"

	gohttpclient "github.com/bozd4g/go-http-client"
	"github.com/sisoputnfrba/tp-2025-1c-BasadOS/tp-so-lib/pkg/errorhandler"
)

type HttpRetryWrapper struct {
	client  *gohttpclient.Client
	retrier *Retrier
	logger  *slog.Logger
}

func NewHttpRetryWrapper(client *gohttpclient.Client, retrier *Retrier) *HttpRetryWrapper {
	if retrier == nil {
		retrier = NewHttpRetrier()
	}

	return &HttpRetryWrapper{
		client:  client,
		retrier: retrier,
		logger:  slog.Default(),
	}
}

func (w *HttpRetryWrapper) WithLogger(logger *slog.Logger) *HttpRetryWrapper {
	w.logger = logger
	return w
}

func (w *HttpRetryWrapper) Get(ctx context.Context, path string, options ...gohttpclient.Option) (*gohttpclient.Response, error) {
	var response *gohttpclient.Response
	var lastErr error

	err := w.retrier.ExecuteWithContext(ctx, func() error {
		resp, err := w.client.Get(ctx, path, options...)
		if err != nil {
			lastErr = err
			w.logger.Debug("HTTP GET failed, will retry",
				"path", path,
				"error", err.Error())
			return err
		}
		response = resp
		return nil
	})

	if err != nil {
		return nil, lastErr
	}
	return response, nil
}

func (w *HttpRetryWrapper) Post(ctx context.Context, path string, options ...gohttpclient.Option) (*gohttpclient.Response, error) {
	var response *gohttpclient.Response
	var lastErr error

	err := w.retrier.ExecuteWithContext(ctx, func() error {
		resp, err := w.client.Post(ctx, path, options...)
		if err != nil {
			lastErr = err
			w.logger.Debug("HTTP POST failed, will retry",
				"path", path,
				"error", err.Error())
			return err
		}
		response = resp
		return nil
	})

	if err != nil {
		return nil, lastErr
	}
	return response, nil
}

// Put performs a PUT request with retry logic
func (w *HttpRetryWrapper) Put(ctx context.Context, path string, options ...gohttpclient.Option) (*gohttpclient.Response, error) {
	var response *gohttpclient.Response
	var lastErr error

	err := w.retrier.ExecuteWithContext(ctx, func() error {
		resp, err := w.client.Put(ctx, path, options...)
		if err != nil {
			lastErr = err
			w.logger.Debug("HTTP PUT failed, will retry",
				"path", path,
				"error", err.Error())
			return err
		}
		response = resp
		return nil
	})

	if err != nil {
		return nil, lastErr
	}
	return response, nil
}

func (w *HttpRetryWrapper) Delete(ctx context.Context, path string, options ...gohttpclient.Option) (*gohttpclient.Response, error) {
	var response *gohttpclient.Response
	var lastErr error

	err := w.retrier.ExecuteWithContext(ctx, func() error {
		resp, err := w.client.Delete(ctx, path, options...)
		if err != nil {
			lastErr = err
			w.logger.Debug("HTTP DELETE failed, will retry",
				"path", path,
				"error", err.Error())
			return err
		}
		response = resp
		return nil
	})

	if err != nil {
		return nil, lastErr
	}
	return response, nil
}

func (w *HttpRetryWrapper) PerformJsonRequest(
	ctx context.Context,
	method string,
	path string,
	requestBody interface{},
	responseTarget interface{},
	repositoryClass string,
	options ...gohttpclient.Option,
) errorhandler.ApiError {

	var apiErr errorhandler.ApiError

	err := w.retrier.ExecuteWithContext(ctx, func() error {
		var bodyOptions []gohttpclient.Option
		if requestBody != nil {
			body, err := json.Marshal(requestBody)
			if err != nil {
				apiErr = errorhandler.NewInternalServerApiError(ctx,
					"HTTP Request Error",
					"failed to serialize request body",
					repositoryClass,
					err)
				return apiErr
			}
			bodyOptions = append(bodyOptions, gohttpclient.WithBody(body))
		}

		allOptions := append(bodyOptions, options...)

		var response *gohttpclient.Response
		var err error

		switch method {
		case "GET":
			response, err = w.client.Get(ctx, path, allOptions...)
		case "POST":
			response, err = w.client.Post(ctx, path, allOptions...)
		case "PUT":
			response, err = w.client.Put(ctx, path, allOptions...)
		case "DELETE":
			response, err = w.client.Delete(ctx, path, allOptions...)
		default:
			apiErr = errorhandler.NewInternalServerApiError(ctx,
				"HTTP Request Error",
				"unsupported HTTP method: "+method,
				repositoryClass,
				nil)
			return apiErr
		}

		if err != nil {
			w.logger.Debug("HTTP request failed, will retry",
				"method", method,
				"path", path,
				"error", err.Error())
			apiErr = errorhandler.NewInternalServerApiError(ctx,
				"HTTP Request Error",
				"request failed: "+err.Error(),
				repositoryClass,
				err)
			return apiErr
		}

		if responseTarget != nil {
			if err = json.Unmarshal(response.Body(), responseTarget); err != nil {
				apiErr = errorhandler.NewInternalServerApiError(ctx,
					"HTTP Request Error",
					"failed to deserialize response",
					repositoryClass,
					err)
				return apiErr
			}
		}

		return nil
	})

	if err != nil {
		if apiErr != nil {
			return apiErr
		}
		return errorhandler.NewInternalServerApiError(ctx,
			"HTTP Request Error",
			"request failed after retries: "+err.Error(),
			repositoryClass,
			err)
	}

	return nil
}
