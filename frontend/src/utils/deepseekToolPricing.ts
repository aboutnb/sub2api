// The stored per_request field uses each tool's native unit, not always one call.
const toolUnits: Record<string, { label: string; suffix: string }> = {
  'deepseek-tools-search': { label: 'perRequest', suffix: 'perUnitRequest' },
  'deepseek-tools-fetch': { label: 'perRequest', suffix: 'perUnitRequest' },
  'deepseek-tools-ocr': { label: 'perPage', suffix: 'perUnitPage' },
  'deepseek-tools-tts': { label: 'perMillionChars', suffix: 'perUnitMillionChars' },
  'deepseek-tools-asr': { label: 'perHour', suffix: 'perUnitHour' },
}

export function deepSeekToolUnit(model: string) {
  const name = model.trim().toLowerCase()
  return toolUnits[name] ?? toolUnits[name.replace(/^deepseek-(search|fetch|ocr|tts|asr)$/, 'deepseek-tools-$1')]
}
