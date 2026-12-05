package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// Only authenticated in-process bridges call this on gateway results. There is
// deliberately no endpoint accepting an arbitrary download URL from a client.
var creativeImageDownloader = sync.OnceValue(func() *ImageResultUploader {
	return NewImageResultUploader(nil, "", defaultImageMaxDownloadBytes, newImageDownloadHTTPClient(nil))
})

func InlineCreativeImages(ctx context.Context, body []byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	return creativeImageDownloader().inlineCreativeImages(ctx, body)
}

func (u *ImageResultUploader) inlineCreativeImages(ctx context.Context, body []byte) ([]byte, error) {
	var root map[string]json.RawMessage
	if json.Unmarshal(body, &root) != nil || root == nil {
		return body, nil
	}
	target := root
	nested := false
	if root["result"] != nil {
		var result map[string]json.RawMessage
		if json.Unmarshal(root["result"], &result) == nil && result != nil {
			target = result
			nested = true
		}
	}
	var items []map[string]json.RawMessage
	if json.Unmarshal(target["data"], &items) != nil || len(items) == 0 || len(items) > 16 {
		return body, nil
	}
	changed := false
	var total int64
	var persistenceErr error
	limit := defaultImageMaxDownloadBytes
	if u.maxDownloadBytes > 0 && u.maxDownloadBytes < limit {
		limit = u.maxDownloadBytes
	}
	for _, item := range items {
		var url, b64 string
		_ = json.Unmarshal(item["url"], &url)
		_ = json.Unmarshal(item["b64_json"], &b64)
		if url == "" || b64 != "" {
			continue
		}
		if total >= limit {
			persistenceErr = errors.New("creative image response exceeds download limit")
			break
		}
		// The shared downloader is immutable. Bound this read by the response's
		// remaining allowance, rather than applying the whole limit per image.
		bounded := *u
		bounded.maxDownloadBytes = limit - total
		data, mime, err := bounded.fetchImageBytes(ctx, item)
		if err != nil {
			persistenceErr = err
			break
		}
		total += int64(len(data))
		item["b64_json"], _ = json.Marshal(base64.StdEncoding.EncodeToString(data))
		item["mime_type"], _ = json.Marshal(mime)
		delete(item, "url")
		changed = true
	}
	if !changed {
		return body, persistenceErr
	}
	target["data"], _ = json.Marshal(items)
	if nested {
		root["result"], _ = json.Marshal(target)
		// Async clients must use the result bytes, not the expired convenience URL.
		delete(root, "image_url")
	}
	result, err := json.Marshal(root)
	if err != nil {
		return body, err
	}
	return result, persistenceErr
}
