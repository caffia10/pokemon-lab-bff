package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func get[T any](hCli *http.Client, url string) (T, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		var zero T
		return zero, err
	}

	return doRequestAndDecode[T](hCli, url, req)
}

func getByPost[T any](hCli *http.Client, url string, body any) (T, error) {

	bodyByte, err := json.Marshal(body)
	if err != nil {
		var zero T
		return zero, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyByte))
	if err != nil {
		var zero T
		return zero, err
	}
	req.Header.Set("Content-Type", "application/json")

	return doRequestAndDecode[T](hCli, url, req)
}

func post(hCli *http.Client, url string, body any) error {

	bodyByte, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(bodyByte))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := hCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return upstreamError(url, resp)
	}

	return nil
}

func put(hCli *http.Client, url string, body any) error {
	bodyByte, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", url, bytes.NewReader(bodyByte))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := hCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return upstreamError(url, resp)
	}

	return nil
}

func delete(hCli *http.Client, url string) error {
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	resp, err := hCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return upstreamError(url, resp)
	}

	return nil
}
func doRequestAndDecode[T any](hCli *http.Client, url string, req *http.Request) (T, error) {
	resp, err := hCli.Do(req)

	if err != nil {
		var zero T
		return zero, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var zero T
		return zero, upstreamError(url, resp)
	}

	var decodeResponse T
	jsonDecoder := json.NewDecoder(resp.Body)
	if err := jsonDecoder.Decode(&decodeResponse); err != nil {
		var zero T
		return zero, err
	}

	return decodeResponse, nil
}

// UpstreamError is a non-2xx answer from a downstream service. It keeps the status so the
// error handler can tell "the caller asked for something wrong" (relay it) from "the service
// broke" (our 500), and the body so the detail reaches the logs.
type UpstreamError struct {
	Method     string
	URL        string
	StatusCode int
	Body       string
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("%s %s failed, status code: %d, body: %q", e.Method, e.URL, e.StatusCode, e.Body)
}

func upstreamError(url string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return &UpstreamError{
		Method:     resp.Request.Method,
		URL:        url,
		StatusCode: resp.StatusCode,
		Body:       string(body),
	}
}
