function parseObject(value) {
  var current = value
  for (var depth = 0; depth < 3 && typeof current === 'string'; depth += 1) {
    var text = current.trim()
    if (!text) return {}
    try {
      current = JSON.parse(text)
    } catch (_) {
      return {}
    }
  }
  return current && typeof current === 'object' && !Array.isArray(current) ? current : {}
}

function firstObject() {
  for (var i = 0; i < arguments.length; i += 1) {
    var parsed = parseObject(arguments[i])
    if (Object.keys(parsed).length > 0) return parsed
  }
  return {}
}

function normalizeDeepReport(report) {
  var source = parseObject(report)
  var pageData = parseObject(source.pageData || source.page_data)
  return Object.assign({}, source, {
    pageData: {
      overview: firstObject(pageData.overview, source.overview, source.overview_json, source.overviewJson),
      decode: firstObject(pageData.decode, source.decode, source.decode_json, source.decodeJson),
      secret: firstObject(pageData.secret, source.secret, source.secret_json, source.secretJson),
      track: firstObject(pageData.track, source.track, source.track_json, source.trackJson),
    },
  })
}

function hasDeepReportContent(report) {
  var pageData = normalizeDeepReport(report).pageData
  var overview = pageData.overview
  var decode = pageData.decode
  var secret = pageData.secret
  return (
    Object.keys(overview).length > 0
    || (Array.isArray(decode.signals) && decode.signals.length > 0)
    || (Array.isArray(secret.morningSteps) && secret.morningSteps.length > 0)
    || (Array.isArray(secret.eveningSteps) && secret.eveningSteps.length > 0)
    || (Array.isArray(secret.internalSteps) && secret.internalSteps.length > 0)
  )
}

module.exports = {
  parseObject,
  normalizeDeepReport,
  hasDeepReportContent,
}
