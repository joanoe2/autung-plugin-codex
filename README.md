# Autung — ChatGPT and Codex plugin

This repository packages the Autung Spanish-language STEM lesson pipeline as a skills-only plugin. The plugin and its supporting assets live in [`plugins/autung/`](plugins/autung/); the repo marketplace is declared at [`.agents/plugins/marketplace.json`](.agents/plugins/marketplace.json).

## Share with a ChatGPT workspace

A workspace admin can import this GitHub marketplace:

1. In ChatGPT, open **Admin → Plugins → Add → Import marketplace**.
2. Set **Source** to `https://github.com/joanoe2/autung-plugin-codex`.
3. Set **Path** to `.agents/plugins` and **Branch** to `main`.
4. Import it, then make the Autung plugin available to the desired workspace roles.

Members can then install Autung from their workspace's Plugins directory and invoke it in a new Chat or Work conversation. Workspace marketplace syncs are managed by ChatGPT; an admin can request **Sync now** after updates.

## Publish for everyone

To submit to the public ChatGPT/Codex plugin directory, create a ZIP of the contents of `plugins/autung/` (include the hidden `.codex-plugin/` directory and the complete `skills/` tree), then upload it at [platform.openai.com/plugins](https://platform.openai.com/plugins). Complete the listing and review steps; the plugin becomes public after approval and publication.

## What's included and limitations

- Seven bundled skills for source decomposition, learning design, lesson planning, Moodle HTML, verification, observability, and preschool.
- Supporting templates, references, and assets for Moodle and preschool lessons.
- The plugin provides instructions and resources only. It does not include an MCP server, connect to Moodle, or guarantee ChatGPT worker-model routing from the model table.
- All generated educational content should be in Spanish; code identifiers remain unchanged.
