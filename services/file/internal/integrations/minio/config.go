package minio

import (
	"fmt"
	"math"
	"net/url"
	"time"
)

type Config struct {
	Endpoint        string
	PublicEndpoint  string
	AccessKey       string
	SecretKey       string
	Bucket          string
	Region          string
	Secure          bool
	PublicSecure    bool
	CreateBucket    bool
	Timeout         time.Duration
	MaxInspectBytes int64
	TempDir         string
	SettleDelay     time.Duration
}

func (c Config) Validate() error {
	for _, endpoint := range []string{c.Endpoint, c.PublicEndpoint} {
		u, err := url.Parse("http://" + endpoint)
		if endpoint == "" || err != nil || u.Host != endpoint || u.Path != "" || u.User != nil {
			return fmt.Errorf("MinIO endpoints must be host[:port]")
		}
	}
	if c.AccessKey == "" || c.SecretKey == "" || c.Bucket == "" || c.Region == "" || c.Timeout <= 0 || c.MaxInspectBytes <= 0 || c.MaxInspectBytes == math.MaxInt64 || c.SettleDelay <= 0 {
		return fmt.Errorf("MinIO credentials, bucket, region and positive limits are required")
	}
	return nil
}
