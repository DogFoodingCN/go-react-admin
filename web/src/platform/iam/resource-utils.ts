import type { ResourceItem, ResourceNode } from './api'

/** Build a flat id→ResourceNode map from a tree (recursive). */
export function buildResourceMap(nodes: ResourceNode[]): Map<string, ResourceNode> {
  const map = new Map<string, ResourceNode>()
  const walk = (items: ResourceNode[]) => {
    for (const n of items) {
      map.set(n.id, n)
      if (n.children?.length) walk(n.children)
    }
  }
  walk(nodes)
  return map
}

/**
 * Given a set of checked resource IDs and the full resource map, return the
 * minimal set needed for the backend: the checked IDs plus all menu-type
 * ancestors required to satisfy the hierarchy.
 *
 * Tree parent-child propagation (checkStrictly) is DISABLED so this function
 * is the only place that adds menu ancestors.
 */
export function expandWithMenuAncestors(
  checkedIds: string[],
  resourceMap: Map<string, ResourceNode>,
): string[] {
  const result = new Set(checkedIds)
  for (const id of checkedIds) {
    let current = resourceMap.get(id)
    while (current?.parent_id) {
      const parent = resourceMap.get(current.parent_id)
      if (!parent) break
      if (parent.type === 'menu') {
        result.add(parent.id)
      }
      current = parent
    }
  }
  return [...result]
}

/** Build tree from a flat resource list (sorted by sort asc). */
export function buildTreeFromFlat(flat: ResourceItem[]): ResourceNode[] {
  const map = new Map<string, ResourceNode>()
  const roots: ResourceNode[] = []
  for (const item of flat) {
    map.set(item.id, { ...item, children: [] })
  }
  for (const item of flat) {
    const node = map.get(item.id)!
    if (item.parent_id && map.has(item.parent_id)) {
      map.get(item.parent_id)!.children!.push(node)
    } else {
      roots.push(node)
    }
  }
  // Strip empty children arrays
  const clean = (nodes: ResourceNode[]): ResourceNode[] =>
    nodes
      .sort((a, b) => a.sort - b.sort)
      .map((n) => ({
        ...n,
        children: n.children?.length ? clean(n.children) : undefined,
      }))
  return clean(roots)
}
