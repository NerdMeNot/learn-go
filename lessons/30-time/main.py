from datetime import datetime, timedelta, timezone

start = datetime(2026, 11, 28, 15, 30, tzinfo=timezone.utc)
timeout = timedelta(seconds=90)
print("timeout:", timeout)

end = start + timeout
print("end:", end.strftime("%Y-%m-%d %H:%M:%S"))
print("RFC 3339:", end.isoformat())

xmas = datetime.strptime("2026-12-25", "%Y-%m-%d").replace(tzinfo=timezone.utc)
print("until Christmas:", xmas - start)
print("before?", start < xmas)
