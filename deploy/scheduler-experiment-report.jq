# jq -n -f deploy/scheduler-experiment-report.jq < gateway.jsonl
reduce (inputs | select(.msg == "scheduler latency experiment")) as $row
  ({}; (.[$row.group_id | tostring][$row.arm]) |=
    ((. // {attempts:0, selected:0, scheduler_ms_total:0})
    | .attempts += 1
    | .selected += (if $row.selected then 1 else 0 end)
    | .scheduler_ms_total += $row.scheduler_ms))
| map_values(map_values(. + {
    selection_success_rate:(.selected / .attempts),
    mean_scheduler_ms:(.scheduler_ms_total / .attempts)
  }))
