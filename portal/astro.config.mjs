import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  integrations: [
    starlight({
      title: 'designkit',
      description: 'Cross-platform design governance, W3C DTCG tokens, Design DNAs, and deterministic anti-slop auditing.',
      customCss: [
        './src/styles/designkit-portal.css'
      ],
      sidebar: [
        {
          label: 'Foundations',
          items: [
            { label: 'Overview', slug: 'index' },
            { label: 'Ethos & Grammar', slug: 'foundations/ethos' },
            { label: 'Anti-Slop Guardrails', slug: 'foundations/anti-patterns' }
          ]
        },
        {
          label: 'Design DNAs & Motifs',
          items: [
            { label: 'Archetype Catalog', slug: 'dnas/catalog' },
            { label: 'Interactive Specimen Workbench', slug: 'specimens/workbench' }
          ]
        },
        {
          label: 'Multi-Platform & Tooling',
          items: [
            { label: 'Native Targets & 3-Tier Charts', slug: 'native/multi-platform' }
          ]
        }
      ]
    })
  ]
});
