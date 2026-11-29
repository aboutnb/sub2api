import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { parse } from 'vue/compiler-sfc'

describe('operations selection button contract', () => {
  it.each(['AIOpsView', 'ControlledExperimentsView', 'HarvestFlowView', 'GroupCacheTestView', 'LotteryView', 'DashboardView', 'orders/AdminPaymentDashboardView', '../KeyUsageView'])(
    '%s uses shared pressed-state buttons without independent color overrides',
    (name) => {
      const { descriptor } = parse(readFileSync(`src/views/admin/${name}.vue`, 'utf8'))
      const root = descriptor.template!.ast!
      type Node = typeof root.children[number]
      type Element = Extract<Node, { type: 1 }>
      const choices: Element[] = []
      function visit(nodes: Node[]) {
        for (const node of nodes) {
          if (node.type !== 1) continue
          if (node.tag === 'button' && node.props.some(prop =>
            prop.type === 7 && prop.name === 'bind' &&
            prop.arg?.type === 4 && prop.arg.content === 'aria-pressed')) choices.push(node)
          visit(node.children)
        }
      }
      visit(root.children)
      expect(choices.length).toBeGreaterThan(0)
      for (const choice of choices) {
        const attr = choice.props.find(prop => prop.type === 6 && prop.name === 'class')
        const classes = attr?.type === 6 ? attr.value?.content.split(/\s+/) : []
        if (classes?.includes('selection-row')) {
          expect(choice.props.some(prop => prop.type === 6 && prop.name === 'type' && prop.value?.content === 'button')).toBe(true)
        } else {
          expect(classes).toEqual(expect.arrayContaining(['btn', 'btn-ghost']))
        }
        expect(choice.props.some(prop => prop.type === 7 && prop.name === 'bind' &&
          prop.arg?.type === 4 && prop.arg.content === 'class')).toBe(false)
      }
    },
  )
})
