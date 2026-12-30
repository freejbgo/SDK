/** Matches control/internal/nodegroup.PublicGroupID (migration 005). */
export const PUBLIC_NODE_GROUP_ID = '00000000-0000-4000-8000-000000000001'

export function nodeGroupSelectValue(nodeGroupId: string): string {
  return nodeGroupId === PUBLIC_NODE_GROUP_ID ? '' : nodeGroupId
}