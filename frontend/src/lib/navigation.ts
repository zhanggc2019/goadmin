import type { NavGroup } from '@/types/layout'

// Reuse the authorized menu tree for navigation, search and breadcrumbs.
export function navigationLinks(
  groups: NavGroup[],
  parents: string[] = []
): Array<{
  title: string
  url: string
  icon?: string
  external: boolean
  parents: string[]
  badge?: string
}> {
  return groups.flatMap((group) => {
    if (group.items?.length)
      return navigationLinks(group.items, [...parents, group.title])
    if (!group.url) return []
    return [
      {
        title: group.title,
        url: String(group.url),
        icon: group.icon,
        external: !!group.is_frame,
        parents,
        badge: group.badge,
      },
    ]
  })
}
