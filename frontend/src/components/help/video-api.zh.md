## Seedance 视频 API（Ark）

使用绑定到支持 Seedance 的 OpenAI 分组的本站 API Key。将 `API_BASE_URL` 设为本站网关根地址，省略 `/v1`，将 `SEEDANCE_API_KEY` 设为该密钥。示例使用 `doubao-seedance`，请换成分组对外提供的模型 ID。以下创建请求会提交实际的视频任务。

```sh
curl -sS "$API_BASE_URL/api/v3/contents/generations/tasks" \
  -H "Authorization: Bearer $SEEDANCE_API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"doubao-seedance","content":[{"type":"text","text":"海浪缓缓涌向沙滩"}]}'
```

将创建响应中的 `id` 设为 `TASK_ID`，用创建时的同一把密钥查询。`queued` 或 `running` 时稍后再查。`succeeded` 时从 `content.video_url` 下载视频，下载链接无需携带本站密钥。成功任务按上游返回的 `usage.completion_tokens` 结算。

```sh
curl -sS "$API_BASE_URL/api/v3/contents/generations/tasks/$TASK_ID" -H "Authorization: Bearer $SEEDANCE_API_KEY"
```

如需取消排队中的任务，调用 `DELETE /api/v3/contents/generations/tasks/{id}` 并携带同一密钥。

## MiniMax-H3 视频 API

使用绑定到已配置 H3 视频价格的 MiniMax 分组的本站密钥 `H3_API_KEY`，通过 JSON 提交提示词。`seconds` 使用整数字符串。示例创建一个 6 秒视频，将按该分组的时长报价结算。

```sh
curl -sS "$API_BASE_URL/v1/videos" \
  -H "Authorization: Bearer $H3_API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"MiniMax-H3","prompt":"海浪缓缓涌向沙滩","seconds":"6"}'
```

将返回的 `id`（部分兼容中转返回 `task_id`）设为 `TASK_ID`，用创建时的密钥查询。原生任务完成时返回 `status: completed` 和 `metadata.url`。也可以向本站内容端点请求下载地址。

```sh
curl -sS "$API_BASE_URL/v1/videos/$TASK_ID" -H "Authorization: Bearer $H3_API_KEY"
curl -sS -D - -o /dev/null "$API_BASE_URL/v1/videos/$TASK_ID/content" -H "Authorization: Bearer $H3_API_KEY"
```

原生内容端点在任务完成后返回 `302`，使用新的 HTTPS 请求下载 `Location` 指向的视频，仅向本站网关发送本站密钥。任务进行中请重复查询任务 ID，重复提交创建请求可能产生另一笔费用。
