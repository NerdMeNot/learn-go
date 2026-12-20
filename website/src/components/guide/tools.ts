// What a recorded assistant was allowed to use, from the recording's own settings
// (tools/record-assistant writes settings.allowed_tools). Null when the recording doesn't say.
export function allowedTools(rec: any): { tools: string[]; canRun: boolean } | null {
  const tools = rec?.settings?.allowed_tools
  if (!Array.isArray(tools) || tools.length === 0) return null
  return { tools: tools.map(String), canRun: tools.some((t: string) => /^(Bash|PowerShell)/.test(t)) }
}
