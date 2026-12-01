// Read-only diagnostics for the usage-log date filter. Run on the affected page.
// No network requests, storage writes, cookies, or authentication data are read.
(() => {
  const now = new Date()
  const start = new Date(now)
  start.setHours(0, 0, 0, 0)
  const end = new Date(now)
  end.setHours(23, 59, 59, 999)
  const search = new URL(window.location.href).searchParams
  const diagnostics = {
    browser: navigator.userAgent,
    timeZone: Intl.DateTimeFormat().resolvedOptions().timeZone,
    offsetMinutes: now.getTimezoneOffset(),
    currentLocal: now.toString(),
    currentUTC: now.toISOString(),
    todayStartLocal: start.toString(),
    todayStartUTC: start.toISOString(),
    todayEndLocal: end.toString(),
    todayEndUTC: end.toISOString(),
    appliedStartTimestamp: search.get('startTime'),
    appliedEndTimestamp: search.get('endTime'),
    visibleDateInputs: Array.from(
      document.querySelectorAll('input[type="datetime-local"]'),
      (input) => input.value,
    ),
  }
  console.log(JSON.stringify(diagnostics, null, 2))
  return diagnostics
})()
