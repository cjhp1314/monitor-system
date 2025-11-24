package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

type VictoriaMetricsService struct {
	baseURL string
	client  *http.Client
}

func NewVictoriaMetricsService(baseURL string) *VictoriaMetricsService {
	return &VictoriaMetricsService{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// WriteMetrics 写入指标数据（接收Telegraf格式的数据）
func (v *VictoriaMetricsService) WriteMetrics(data []byte) error {
	endpoint := fmt.Sprintf("%s/api/v1/import/prometheus", v.baseURL)
	
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "text/plain")

	resp, err := v.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("VictoriaMetrics error: %s - %s", resp.Status, string(body))
	}

	return nil
}

// QueryMetrics 查询指标数据
func (v *VictoriaMetricsService) QueryMetrics(query string, start, end time.Time) (map[string]interface{}, error) {
	endpoint := fmt.Sprintf("%s/api/v1/query_range", v.baseURL)
	
	params := url.Values{}
	params.Set("query", query)
	params.Set("start", start.Format(time.RFC3339))
	params.Set("end", end.Format(time.RFC3339))
	params.Set("step", "15s")

	fullURL := fmt.Sprintf("%s?%s", endpoint, params.Encode())
	
	resp, err := v.client.Get(fullURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("VictoriaMetrics query error: %s - %s", resp.Status, string(body))
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}

