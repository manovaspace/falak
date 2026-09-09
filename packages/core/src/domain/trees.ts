import type { Category, Location } from "./types";

export interface LocationNode extends Location {
  children: LocationNode[];
}

export interface CategoryNode extends Category {
  children: CategoryNode[];
}

/**
 * Compute materialized breadcrumb path: /parentId/id or /parentPath/id.
 * If parentId is null or empty, returns `/${cleanId}`.
 */
export function computePath(
  parentId: string | null,
  id: string,
  parentPath?: string,
): string {
  const cleanId = id.replace(/^\/+/, "");
  if (!parentId) {
    return `/${cleanId}`;
  }
  if (parentPath) {
    const cleanParent = parentPath.endsWith("/")
      ? parentPath.slice(0, -1)
      : parentPath;
    return `${cleanParent}/${cleanId}`;
  }
  const cleanParentId = parentId.replace(/^\/+/, "");
  return `/${cleanParentId}/${cleanId}`;
}

/**
 * Build hierarchical location tree from flat location array.
 * Preserves input order and gracefully handles orphans as roots.
 */
export function buildLocationTree(locations: Location[]): LocationNode[] {
  const nodeMap = new Map<string, LocationNode>();
  for (const loc of locations) {
    nodeMap.set(loc.id, { ...loc, children: [] });
  }

  const roots: LocationNode[] = [];
  for (const loc of locations) {
    const node = nodeMap.get(loc.id)!;
    if (loc.parentId && nodeMap.has(loc.parentId)) {
      nodeMap.get(loc.parentId)!.children.push(node);
    } else {
      roots.push(node);
    }
  }

  return roots;
}

/**
 * Build hierarchical category tree from flat category array.
 */
export function buildCategoryTree(categories: Category[]): CategoryNode[] {
  const nodeMap = new Map<string, CategoryNode>();
  for (const cat of categories) {
    nodeMap.set(cat.id, { ...cat, children: [] });
  }

  const roots: CategoryNode[] = [];
  for (const cat of categories) {
    const node = nodeMap.get(cat.id)!;
    if (cat.parentId && nodeMap.has(cat.parentId)) {
      nodeMap.get(cat.parentId)!.children.push(node);
    } else {
      roots.push(node);
    }
  }

  return roots;
}

/**
 * Returns ancestor chain from root down to immediate parent (breadcrumb order).
 * Cycle-safe: terminates if circular reference is encountered.
 */
export function getAncestors<T extends { id: string; parentId: string | null }>(
  items: T[],
  id: string,
): T[] {
  const map = new Map<string, T>(items.map((it) => [it.id, it]));
  const ancestors: T[] = [];
  const visited = new Set<string>([id]);

  let current = map.get(id);
  while (current?.parentId) {
    if (visited.has(current.parentId)) {
      break;
    }
    visited.add(current.parentId);
    const parent = map.get(current.parentId);
    if (!parent) break;
    ancestors.unshift(parent);
    current = parent;
  }

  return ancestors;
}

/**
 * Look up all descendant ids using path prefix matching and segment parsing.
 */
export function getDescendantIds<T extends { id: string; path: string }>(
  items: T[],
  ancestorId: string,
): string[] {
  const ancestor = items.find((it) => it.id === ancestorId);
  const ancestorPath = ancestor?.path;

  return items
    .filter((item) => {
      if (item.id === ancestorId) return false;
      if (ancestorPath) {
        const prefix = ancestorPath.endsWith("/")
          ? ancestorPath
          : `${ancestorPath}/`;
        if (item.path.startsWith(prefix)) return true;
      }
      const segments = item.path.split("/").filter(Boolean);
      const idx = segments.indexOf(ancestorId);
      return idx >= 0 && idx < segments.length - 1;
    })
    .map((item) => item.id);
}

/**
 * Flatten tree back to array.
 */
export function flattenTree<T extends { children?: T[] }>(nodes: T[]): T[] {
  const result: T[] = [];
  function traverse(node: T) {
    result.push(node);
    if (node.children) {
      for (const child of node.children) {
        traverse(child);
      }
    }
  }
  for (const root of nodes) {
    traverse(root);
  }
  return result;
}

/**
 * Search tree node recursively by id.
 */
export function findNode<T extends { id: string; children?: T[] }>(
  nodes: T[],
  id: string,
): T | null {
  for (const node of nodes) {
    if (node.id === id) return node;
    if (node.children) {
      const found = findNode(node.children, id);
      if (found) return found;
    }
  }
  return null;
}
