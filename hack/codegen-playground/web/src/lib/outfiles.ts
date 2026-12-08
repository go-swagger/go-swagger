// Reading the guest filesystem back, kept out of the worker so it can be tested without a guest.

// The shape of the shim's in-memory nodes that this module relies on.
export type Node = { contents?: Map<string, Node>; data?: Uint8Array };

const decoder = new TextDecoder();

// readFiles returns the text of each path below root. A path the guest listed but did not leave
// behind is skipped: the listing and the tree come from the same run, so this does not happen unless
// the command changes.
export function readFiles(root: Node, paths: string[]): { path: string; text: string }[] {
  const files: { path: string; text: string }[] = [];
  for (const path of paths) {
    let node: Node | undefined = root;
    for (const part of path.split('/')) {
      node = node?.contents?.get(part);
    }
    if (node?.data) {
      files.push({ path, text: decoder.decode(node.data) });
    }
  }

  return files;
}
