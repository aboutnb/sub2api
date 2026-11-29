import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { parse } from 'vue/compiler-sfc'

const source = readFileSync('src/views/admin/AccountQualityView.vue', 'utf8')
const { descriptor } = parse(source)
const ast = descriptor.template!.ast!
type TemplateChildNode = typeof ast.children[number]
type ElementNode = Extract<TemplateChildNode, { type: 1 }>
const elements: ElementNode[] = []
function visit(nodes: TemplateChildNode[]) {
  for (const node of nodes) {
    if (node.type !== 1) continue
    elements.push(node)
    visit(node.children)
  }
}
visit(ast.children)
const buttons = elements.filter(node => node.tag === 'button')
function classes(node: ElementNode) {
  const attr = node.props.find(prop => prop.type === 6 && prop.name === 'class')
  return attr?.type === 6 ? attr.value?.content.split(/\s+/) ?? [] : []
}

describe('account quality action styling', () => {
  it('uses shared buttons throughout the page and dialogs', () => {
    expect(buttons.length).toBeGreaterThan(40)
    for (const button of buttons) {
      expect(classes(button), button.loc.source).toContain('btn')
      expect(classes(button).some(name => ['btn-primary', 'btn-secondary', 'btn-ghost', 'btn-danger'].includes(name))).toBe(true)
    }
  })

  it('uses pressed-state ghost buttons for all five selection and enable controls', () => {
    const choices = buttons.filter(node => node.props.some(prop =>
      prop.type === 7 && prop.name === 'bind' &&
      prop.arg?.type === 4 && prop.arg.content === 'aria-pressed'))
    expect(choices).toHaveLength(5)
    for (const choice of choices) expect(classes(choice)).toContain('btn-ghost')
  })

  it('keeps outcome badges presentational rather than interactive', () => {
    expect(buttons.some(node => classes(node).includes('outcome-badge'))).toBe(false)
    expect(elements.some(node => node.tag === 'span' && classes(node).includes('outcome-badge'))).toBe(true)
    expect(descriptor.styles.map(style => style.content).join('\n')).not.toMatch(/\.state-toggle|\.state-enabled|\.state-paused|\.all-accounts\.selected/)
  })
})
