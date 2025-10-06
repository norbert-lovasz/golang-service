wrk.method = "POST"
wrk.body   = '{"SKU":"TSH-RED-M","Qty":1,"TTLSeconds":30}'
wrk.headers["Content-Type"] = "application/json"

request = function()
  return wrk.format("POST", "/v1/reservations", nil, wrk.body)
end
