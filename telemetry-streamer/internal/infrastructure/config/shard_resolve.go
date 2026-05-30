package config

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var statefulSetPodOrdinal = regexp.MustCompile(`-(\d+)$`)

// applyShardResolution adjusts shard settings for Kubernetes StatefulSet pods.
// When SHARD_DISCOVER_TOTAL=true, SHARD_TOTAL is read from the StatefulSet spec.replicas
// so kubectl/helm scale stays in sync without pod-template env updates.
// SHARD_INDEX is taken from the pod hostname suffix (-N) when SHARD_INDEX env is unset,
// which works on Kubernetes 1.27+ (no apps.kubernetes.io/pod-index label required).
func (c *Config) applyShardResolution() {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("SHARD_DISCOVER_TOTAL")), "true") {
		name := strings.TrimSpace(os.Getenv("STATEFULSET_NAME"))
		ns := strings.TrimSpace(os.Getenv("POD_NAMESPACE"))
		if name != "" && ns != "" {
			if total, err := statefulSetReplicas(ns, name); err != nil {
				slog.Warn("shard total discovery failed, using env SHARD_TOTAL", "err", err)
			} else if total > 0 {
				c.ShardTotal = total
			}
		}
	}

	if strings.TrimSpace(os.Getenv("SHARD_INDEX")) == "" {
		if idx, ok := shardIndexFromHostname(); ok {
			c.ShardIndex = idx
		}
	}
}

func shardIndexFromHostname() (int, bool) {
	host, err := os.Hostname()
	if err != nil {
		return 0, false
	}
	m := statefulSetPodOrdinal.FindStringSubmatch(host)
	if len(m) != 2 {
		return 0, false
	}
	idx, err := strconv.Atoi(m[1])
	if err != nil || idx < 0 {
		return 0, false
	}
	return idx, true
}

func statefulSetReplicas(namespace, name string) (int, error) {
	token, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/token")
	if err != nil {
		return 0, err
	}
	url := fmt.Sprintf(
		"https://kubernetes.default.svc/apis/apps/v1/namespaces/%s/statefulsets/%s",
		namespace, name,
	)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(token)))
	req.Header.Set("Accept", "application/json")

	client, err := kubernetesHTTPClient()
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return 0, fmt.Errorf("statefulsets get: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var parsed struct {
		Spec struct {
			Replicas int32 `json:"replicas"`
		} `json:"spec"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return 0, err
	}
	if parsed.Spec.Replicas <= 0 {
		return 0, fmt.Errorf("statefulset %s/%s has no replicas", namespace, name)
	}
	return int(parsed.Spec.Replicas), nil
}

func kubernetesHTTPClient() (*http.Client, error) {
	caCert, err := os.ReadFile("/var/run/secrets/kubernetes.io/serviceaccount/ca.crt")
	if err != nil {
		return nil, fmt.Errorf("read kubernetes service account CA: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("parse kubernetes service account CA")
	}
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
		},
	}, nil
}
