package httpclient

import (
	"bytes"
	"encoding/json"
	"fmt"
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

	resp, err := hCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fail to retrieve data from %s, status code: %d", url, resp.StatusCode)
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

	resp, err := hCli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fail to retrieve data from %s, status code: %d", url, resp.StatusCode)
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
		return fmt.Errorf("fail to retrieve data from %s, status code: %d", url, resp.StatusCode)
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
		return zero, fmt.Errorf("fail to retrieve data from %s, status code: %d", url, resp.StatusCode)
	}

	var decodeResponse T
	jsonDecoder := json.NewDecoder(resp.Body)
	if err := jsonDecoder.Decode(&decodeResponse); err != nil {
		var zero T
		return zero, err
	}

	return decodeResponse, nil
}
