## Seedance video API (Ark)

Use a site API key bound to an OpenAI group with Seedance enabled. Set `API_BASE_URL` to the gateway root without `/v1` and `SEEDANCE_API_KEY` to the group's key. Replace `doubao-seedance` with the model ID published by your group. The following POST submits a billable video job.

```sh
curl -sS "$API_BASE_URL/api/v3/contents/generations/tasks" \
  -H "Authorization: Bearer $SEEDANCE_API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"doubao-seedance","content":[{"type":"text","text":"Gentle waves rolling onto a beach"}]}'
```

Set `TASK_ID` to the returned `id` and query with the same key. Poll again for `queued` or `running`. On `succeeded`, download `content.video_url` without the site key. Billing uses the upstream `usage.completion_tokens` for a successful task.

```sh
curl -sS "$API_BASE_URL/api/v3/contents/generations/tasks/$TASK_ID" -H "Authorization: Bearer $SEEDANCE_API_KEY"
```

To cancel a queued task, send `DELETE /api/v3/contents/generations/tasks/{id}` with the same key.

## MiniMax-H3 video API

Set `H3_API_KEY` to a site key bound to a MiniMax group with H3 video pricing. Submit JSON with the prompt and an integer string for `seconds`. This example creates a six-second video at the group's duration rate.

```sh
curl -sS "$API_BASE_URL/v1/videos" \
  -H "Authorization: Bearer $H3_API_KEY" -H 'Content-Type: application/json' \
  -d '{"model":"MiniMax-H3","prompt":"Gentle waves rolling onto a beach","seconds":"6"}'
```

Set `TASK_ID` to the returned `id` (some compatible relays return `task_id`) and query with the same key. A completed native job returns `status: completed` and `metadata.url`. You can also request the download location from the gateway.

```sh
curl -sS "$API_BASE_URL/v1/videos/$TASK_ID" -H "Authorization: Bearer $H3_API_KEY"
curl -sS -D - -o /dev/null "$API_BASE_URL/v1/videos/$TASK_ID/content" -H "Authorization: Bearer $H3_API_KEY"
```

For completed native jobs, the content endpoint returns `302`. Download the HTTPS `Location` in a separate request and send the site key only to the gateway. Poll the existing ID while a job runs. Repeating the creation request can create another billable job.
