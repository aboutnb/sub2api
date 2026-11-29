import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { dirname, resolve } from "node:path";

import { describe, expect, it } from "vitest";

const currentDir = dirname(fileURLToPath(import.meta.url));
const groupsViewSource = readFileSync(
  resolve(currentDir, "../GroupsView.vue"),
  "utf8",
);

describe("groups model allowlist layout", () => {
  it("keeps the toolbar outside of the scrolling list content", () => {
    const template = document.createElement('template');
    // Vue template groups render their children; HTML templates otherwise hide
    // those children in separate document fragments during structural inspection.
    template.innerHTML = groupsViewSource
      .slice('<template>'.length, groupsViewSource.lastIndexOf('</template>'))
      .replace(/<(\/?)template\b/g, '<$1div');
    for (const mode of ['create', 'edit']) {
      const panel = [...template.content.querySelectorAll('div')].find(
        element => element.getAttribute('v-if') === `${mode}ModelAllowlistState.enabled`,
      );
      expect(panel).toBeDefined();
      const scroll = panel!.querySelector('[role="region"]');
      expect(scroll?.classList.contains('overflow-y-auto')).toBe(true);
      expect(scroll?.classList.contains('max-h-64')).toBe(true);
      expect(scroll?.getAttribute('tabindex')).toBe('0');
      const selectAll = [...panel!.querySelectorAll('button')].find(
        button => button.getAttribute('@click') === `selectAllModelAllowlistItems(${mode}ModelAllowlistState)`,
      );
      expect(selectAll).toBeDefined();
      expect(scroll?.contains(selectAll!)).toBe(false);
      expect(selectAll!.compareDocumentPosition(scroll!) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
  });

  it("uses a wide dialog and keeps model pricing controls responsive", () => {
    expect(groupsViewSource).toContain('width="wide"');
    expect(groupsViewSource).toContain(
      "btn btn-secondary shrink-0 whitespace-nowrap",
    );
  });
});
