package config

import (
	"fmt"
	"strconv"
	"time"
)

// 遅延は「基準 ± 揺らぎ」に、まれに「遅いリクエスト」が混ざる形で、リクエストごとに変わる。
type Latency struct {
	Base       time.Duration // 基準
	Jitter     float64       // 揺らぎの幅 (0.3 なら ±30%)
	TailRatio  float64       // 遅いリクエストの割合 (0.02 なら 2%)
	TailFactor float64       // 遅いリクエストは基準の何倍か
}

type Config struct {
	Port    string
	DataDir string // 空なら合成データ。指定すれば series.csv と episodes.csv を読む

	Ads       Latency
	Views     Latency
	Recommend Latency
	Events    Latency // 閲覧イベントの受け付け (メッセージ基盤への送信を模す)
}

// NewConfig は環境変数から設定を作る。getenv は os.Getenv など。
func NewConfig(getenv func(string) string) (*Config, error) {
	var errs []error
	float := func(key string, def float64) float64 {
		v := getenv(key)
		if v == "" {
			return def
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s=%q: %w", key, v, err))
			return def
		}
		return f
	}

	jitter := float("EXTERNAL_JITTER_RATIO", 0.3)
	tailRatio := float("EXTERNAL_TAIL_RATIO", 0.02)
	tailFactor := float("EXTERNAL_TAIL_FACTOR", 2)
	latency := func(name string, defaultBaseMS float64) Latency {
		ms := float("EXTERNAL_"+name+"_BASE_MS", defaultBaseMS)
		return Latency{
			Base:       time.Duration(ms * float64(time.Millisecond)),
			Jitter:     jitter,
			TailRatio:  tailRatio,
			TailFactor: tailFactor,
		}
	}

	cfg := &Config{
		Port:      getenv("EXTERNAL_PORT"),
		DataDir:   getenv("EXTERNAL_DATA_DIR"),
		Ads:       latency("ADS", 100),
		Views:     latency("VIEWS", 150),
		Recommend: latency("RECOMMEND", 250),
		Events:    latency("EVENTS", 150),
	}
	if cfg.Port == "" {
		cfg.Port = "9090"
	}
	if len(errs) > 0 {
		return nil, fmt.Errorf("invalid config: %v", errs)
	}

	for name, l := range map[string]Latency{"ADS": cfg.Ads, "VIEWS": cfg.Views, "RECOMMEND": cfg.Recommend, "EVENTS": cfg.Events} {
		if l.Base < 0 {
			return nil, fmt.Errorf("EXTERNAL_%s_BASE_MS must be >= 0", name)
		}
	}
	if jitter < 0 || jitter >= 1 {
		return nil, fmt.Errorf("EXTERNAL_JITTER_RATIO must be in [0, 1): %v", jitter)
	}
	if tailRatio < 0 || tailRatio > 1 {
		return nil, fmt.Errorf("EXTERNAL_TAIL_RATIO must be in [0, 1]: %v", tailRatio)
	}
	if tailFactor < 1 {
		return nil, fmt.Errorf("EXTERNAL_TAIL_FACTOR must be >= 1: %v", tailFactor)
	}
	return cfg, nil
}
