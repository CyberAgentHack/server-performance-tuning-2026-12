package app

import (
	"fmt"
	"net/http"
	"time"
)

// HealthCheck は、自分自身の /healthz に GET して 200 が返るかを確認する。
// docker のヘルスチェックで使う (distroless のイメージには curl などがないため)。
func HealthCheck(getenv func(string) string) error {
	port := getenv("EXTERNAL_PORT")
	if port == "" {
		port = "9090"
	}
	return checkHealth("http://127.0.0.1:" + port + "/healthz")
}

func checkHealth(url string) error {
	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("unhealthy: status %d", res.StatusCode)
	}
	return nil
}
