/** The code in a highlighted block, for the Copy buttons. Read line by line: the `<pre>`'s own
 *  innerText doubles every blank line. */
export const codeText = (block: Element | null | undefined) =>
  [...(block?.querySelectorAll('.ec-line') ?? [])].map(l => l.textContent!.replace(/\n$/, '')).join('\n')
