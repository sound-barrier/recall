import js from '@eslint/js'
import tseslint from 'typescript-eslint'
import pluginVue from 'eslint-plugin-vue'
import pluginVitest from '@vitest/eslint-plugin'
import pluginTestingLibrary from 'eslint-plugin-testing-library'
import pluginPlaywright from 'eslint-plugin-playwright'
import pluginA11y from 'eslint-plugin-vuejs-accessibility'
import globals from 'globals'

export default tseslint.config(
  {
    // Flag any `// eslint-disable` directive that suppresses nothing — the
    // nolintlint twin of the Go side (allow-unused: false). Keeps suppressions
    // honest and prevents stale ones rotting in the tree.
    linterOptions: { reportUnusedDisableDirectives: 'error' },
  },
  {
    // The ONLY files exempt from linting are generated artifacts we do
    // not author. Everything else — tests, e2e specs, config files, and
    // build scripts — is linted (lint:js runs `eslint .`, not `eslint src`).
    ignores: [
      'dist/',
      'coverage/',
      'wailsjs/',           // Wails v2-generated Go↔JS bindings
      'bindings/',          // wails3-generated bindings (gitignored; appear after any local `task build-mac`)
      'src/client/',        // @hey-api/openapi-ts output (task gen-types)
      'test-results/',      // Playwright run output
      'playwright-report/', // Playwright HTML report
      '**/*-snapshots/',    // Playwright snapshot fixtures
    ],
  },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  ...pluginVue.configs['flat/recommended'],
  // Vue-template accessibility (alt text, aria, label-has-for, …) — catches a11y
  // regressions at lint time, before they reach the axe-core e2e pass. Applies to
  // .vue files (the plugin scopes itself).
  ...pluginA11y.configs['flat/recommended'],
  {
    // The interaction trio flags the deliberate pattern a11y.md documents — a
    // clickable container (plain <div>/<li>, no role/tabindex) with a dedicated
    // keyboard-reachable <button> inside (nesting interactives under role=button
    // is invalid ARIA, see the .leaf-row). axe-core in the e2e suite is the real
    // backstop for keyboard reach, so these static-template heuristics are noise
    // against this design.
    files: ['**/*.vue'],
    rules: {
      'vuejs-accessibility/no-static-element-interactions': 'off',
      'vuejs-accessibility/click-events-have-key-events': 'off',
      'vuejs-accessibility/mouse-events-have-key-events': 'off',
      // WCAG accepts EITHER label nesting OR for/id association; the rule's
      // default demands both. Accept either (the codebase uses both forms).
      'vuejs-accessibility/label-has-for': ['error', { required: { some: ['nesting', 'id'] } }],
      // role="list" on a list-style:none <ul> is intentional, not redundant —
      // Safari/VoiceOver drops the implicit list role when bullets are removed.
      'vuejs-accessibility/no-redundant-roles': 'off',
      // Roving-tabindex ARIA patterns (tablist / grid / listbox-option) put focus
      // on the active child, not the role-bearing container — the correct
      // WAI-ARIA shape (see useTabKeyboardNav). The rule wrongly wants the
      // container focusable.
      'vuejs-accessibility/interactive-supports-focus': 'off',
    },
  },
  {
    // vue-eslint-parser handles the template and hands <script lang="ts"> to the
    // TS parser. projectService + extraFileExtensions make src SFCs type-aware so
    // the bug-catcher rules below can read types through <script setup>.
    files: ['**/*.vue'],
    languageOptions: {
      parserOptions: {
        parser: tseslint.parser,
        projectService: true,
        tsconfigRootDir: import.meta.dirname,
        extraFileExtensions: ['.vue'],
      },
    },
  },
  {
    // .ts under src — the typed program for the type-aware rules below.
    files: ['src/**/*.ts'],
    languageOptions: {
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname, extraFileExtensions: ['.vue'] },
    },
  },
  {
    // Type-aware rules — the Go-side errcheck/staticcheck analog — scoped to the
    // typed src program (`src/**`, exactly what tsconfig.json includes). 16 of
    // tseslint's 23 type-checked rules; config / e2e / .cjs stay syntactic.
    //
    // THREE rules are deliberately OFF — full recommendedTypeChecked isn't
    // cleanly attainable here, because typescript-eslint's type resolution
    // DISAGREES with the type-check on this codebase's Pinia setup-store + generated
    // (openapi) types. `npm run typecheck` (TS 7.1) is the real type gate; where the two
    // differ, eslint is wrong:
    //   - no-unsafe-* (assignment/member-access/call/return/argument): ~374
    //     hits, src ~90% FALSE POSITIVES — "type could not be resolved" on a
    //     store access (matchesStore.x) that the type-check types fine. (markRaw
    //     bundles already typed, circular-import + project-vs-projectService
    //     ruled out.)
    //   - no-unnecessary-type-assertion: its autofix REMOVES load-bearing casts —
    //     eslint thinks `existing.leaver` is already the leaver union, the type-check
    //     sees `string` and needs the narrow. Trusting it broke the type-check across
    //     PivotCrosstab + others. Same resolution gap as no-unsafe-*.
    //   - require-await: style, not bugs (async-no-await returns a resolved
    //     promise); ~93 of 94 hits are test helpers.
    files: ['src/**/*.{ts,vue}'],
    rules: {
      '@typescript-eslint/await-thenable': 'error',
      '@typescript-eslint/no-array-delete': 'error',
      '@typescript-eslint/no-base-to-string': 'error',
      '@typescript-eslint/no-duplicate-type-constituents': 'error',
      '@typescript-eslint/no-floating-promises': 'error',
      '@typescript-eslint/no-for-in-array': 'error',
      '@typescript-eslint/no-implied-eval': 'error',
      '@typescript-eslint/no-misused-promises': 'error',
      '@typescript-eslint/no-redundant-type-constituents': 'error',
      '@typescript-eslint/no-unsafe-enum-comparison': 'error',
      '@typescript-eslint/no-unsafe-unary-minus': 'error',
      '@typescript-eslint/only-throw-error': 'error',
      '@typescript-eslint/prefer-promise-reject-errors': 'error',
      '@typescript-eslint/restrict-plus-operands': 'error',
      '@typescript-eslint/restrict-template-expressions': 'error',
      // A switch over a union must handle every member or say `default` out
      // loud. TECHNICAL_DEBT.md section 11: AggFn was dispatched by five
      // switches, four of which absorbed an unhandled case into `default` and
      // painted an empty column instead of failing. Where a registry fits, use
      // one; where a switch is the honest shape, this keeps it complete.
      '@typescript-eslint/switch-exhaustiveness-check': ['error', {
        considerDefaultExhaustiveForUnions: false,
      }],
      '@typescript-eslint/unbound-method': 'error',
    },
  },
  {
    // Production code drives the app by writing state, never by finding a
    // rendered control and clicking it. TECHNICAL_DEBT.md section 13: the
    // narrow panel's open-flag lived in two places, so setNarrowOpen could not
    // open anything and three features synthesized a click on the trigger
    // instead — addressing it three different ways, two of them by a CSS class
    // that a rename would have broken with a green build.
    //
    // Scoped to querySelector/getElementById results: clicking an element you
    // just created (a download anchor, a hidden file input) is a real browser
    // idiom and stays legal.
    files: ['src/**/*.{ts,vue}'],
    ignores: ['src/**/*.test.ts'],
    rules: {
      'no-restricted-syntax': ['error',
        {
          selector: "CallExpression[callee.property.name='click'][callee.object.callee.property.name=/^(querySelector|getElementById|querySelectorAll)$/]",
          message: 'Drive the app by writing state, not by clicking a control you found in the DOM (root CLAUDE.md; TECHNICAL_DEBT.md section 13). If no state seam exists, add one.',
        },
        // An unbroken import block, enforced. AppMasthead.vue shipped a
        // `const { openRepo } = useExternalLinks()` sitting ABOVE that
        // composable's own import — harmless at runtime (ESM hoists) but a
        // merge-blocking CodeQL alert (js/use-before-declaration), and CodeQL
        // runs after push while this runs in `task lint`.
        //
        // The adjacent-sibling `+` is deliberate: `~` reports every later
        // import (14 findings for one defect), `+` reports exactly one per
        // boundary. The escape is an annotated
        // `eslint-disable-next-line no-restricted-syntax -- <reason>`, which
        // reportUnusedDisableDirectives keeps honest; the one sanctioned
        // reason today is an SFC with two <script> blocks, which
        // vue-eslint-parser merges into a single Program.
        {
          selector: 'Program > :not(ImportDeclaration) + ImportDeclaration',
          message: 'The import block must not be interrupted — move the statement below the last import (CodeQL js/use-before-declaration shipped exactly this way in AppMasthead.vue).',
        },
      ],
    },
  },
  {
    languageOptions: {
      globals: { ...globals.browser },
    },
    rules: {
      'vue/multi-word-component-names': 'off',
      'vue/max-attributes-per-line': 'off',
      'eol-last': 'error',
      'no-empty': ['error', { allowEmptyCatch: true }],
      'no-unused-vars': 'off',
      '@typescript-eslint/no-unused-vars': ['error', {
        varsIgnorePattern: '^_',
        argsIgnorePattern: '^_',
        caughtErrorsIgnorePattern: '^_',
      }],
      // Code-smell ceilings (root CLAUDE.md "Code smells"): nested ternaries
      // read as puzzles — extract a helper or lookup instead; >4 params wants
      // an options object; >4 depth / >3 callback nesting wants extraction;
      // param reassignment hides dataflow.
      'no-nested-ternary': 'error',
      'max-params': ['error', 4],
      'max-depth': ['error', 4],
      'no-param-reassign': 'error',
      'max-nested-callbacks': ['error', 3],
      // The complexity gate (root CLAUDE.md "McCabe cyclomatic complexity
      // ≤ 10 — enforced") — parity with the Go side's gocyclo(10). The
      // whole tree is under the gate; the campaign carve-out block that
      // once exempted stragglers is gone — keep it that way. Must be
      // 'error' — lint:js runs --max-warnings 0.
      complexity: ['error', 10],
    },
  },
  {
    // vue/one-component-per-file enforces one SFC per .vue file — it
    // misfires on .test.ts files that mount several ad-hoc
    // `defineComponent` host wrappers, which is the canonical
    // @vue/test-utils pattern. The rule has no bearing on test helpers.
    files: ['**/*.test.ts'],
    rules: {
      'vue/one-component-per-file': 'off',
    },
  },
  {
    // Vitest unit tests — enforces the documented "no .only / .skip" rule at lint
    // time (no-focused-tests / no-disabled-tests as errors, not a CI grep) plus
    // expect-expect / valid-expect / no-identical-title hygiene.
    files: ['src/**/*.test.ts'],
    plugins: { vitest: pluginVitest },
    rules: {
      ...pluginVitest.configs.recommended.rules,
      'vitest/no-focused-tests': 'error',
      'vitest/no-disabled-tests': 'error',
      // Conditional assertions are a legit, clean test pattern here (e.g. a loop
      // asserting the active item one way and the rest another). Opinion, not a
      // bug-catcher — off.
      'vitest/no-conditional-expect': 'off',
      // unbound-method false-fires on `expect(mock.method).toHaveBeenCalled()` —
      // a vi.fn() mock, not a real this-bearing method. Off in tests (stays on
      // for src, which has zero findings).
      '@typescript-eslint/unbound-method': 'off',
      // Vitest describe > describe > it nesting is structural test grouping,
      // not a callback pyramid — the rule can't tell the difference.
      'max-nested-callbacks': 'off',
    },
  },
  {
    // Testing Library rules for the unit suite (flat/vue). The plugin runs
    // in non-aggressive mode because utils-module is set: rules engage only
    // in files that import from an official @testing-library/* package or
    // from the '@/test-utils' barrel — i.e. exactly the migrated files.
    // The setting must be the full '@/test-utils' specifier, not the
    // conventional bare 'test-utils': detection is endsWith(), and
    // '@vue/test-utils' ends with 'test-utils', which would drag every
    // not-yet-migrated VTU file into the rules. Unmigrated tests import the
    // retiring '@/test-utils/mountApp' / '@/test-utils/mountWidget'
    // modules, which the detection deliberately does not match.
    // custom-renders teaches the plugin that renderApp/renderWidget
    // produce render results.
    ...pluginTestingLibrary.configs['flat/vue'],
    files: ['src/**/*.test.ts'],
    settings: {
      'testing-library/utils-module': '@/test-utils',
      'testing-library/custom-renders': ['renderApp', 'renderWidget'],
    },
  },
  {
    // @vue/test-utils is banned from unit tests — Testing Library is the
    // suite's convention (render via @/test-utils renderApp/renderWidget,
    // query via @testing-library/vue). The test-utils harness modules
    // themselves (non-.test.ts) are outside this block's files glob.
    files: ['src/**/*.test.ts'],
    rules: {
      'no-restricted-imports': ['error', {
        paths: [{
          name: '@vue/test-utils',
          message: 'Unit tests use Testing Library — render via @/test-utils (renderApp/renderWidget) and query via @testing-library/vue.',
        }],
      }],
      // Assert the CONTRACT, not the paint. Each selector below is scoped to
      // expect(), so setup-time writes (seeding el.style.width in a fixture)
      // stay legal — only assertions are policed. The escape is an annotated
      // `eslint-disable-next-line no-restricted-syntax -- <reason>`;
      // reportUnusedDisableDirectives keeps those honest. Sanctioned reasons:
      // aria-hidden decoration, a visual tint encoding a threshold, and a
      // data-* attribute production code reads back (data-widget-id → the
      // drag engine, data-combo-id → click-outside detection).
      'no-restricted-syntax': ['error',
        {
          selector: "CallExpression[callee.property.name='toHaveClass']",
          message: 'Assert ARIA state or visible text, not CSS classes (root CLAUDE.md). A class that encodes a threshold tint is the sanctioned exception: eslint-disable-next-line no-restricted-syntax -- <reason>.',
        },
        {
          selector: "CallExpression[callee.property.name='toHaveStyle']",
          message: 'Style assertions pin the paint, not the contract — assert the ARIA value that drives it (a meter exposes aria-valuenow).',
        },
        {
          selector: "CallExpression[callee.name='expect'] MemberExpression[object.property.name='style']",
          message: 'Reading .style.* inside expect() asserts presentation — assert the semantic state instead.',
        },
        {
          selector: "CallExpression[callee.name='expect'] MemberExpression[property.name=/^(className|classList)$/]",
          message: 'Class inspection inside expect() — assert semantics, not classes.',
        },
        {
          selector: "CallExpression[callee.property.name='toHaveAttribute'][arguments.0.value=/^data-/]",
          message: 'data-* is internal wiring in a unit test — assert the user-facing contract. A data-* the app itself reads back is the sanctioned exception (annotated disable).',
        },
        {
          selector: "CallExpression[callee.property.name='getAttribute'][arguments.0.value=/^data-/]",
          message: 'data-* is internal wiring in a unit test — assert the user-facing contract. A data-* the app itself reads back is the sanctioned exception (annotated disable).',
        },
      ],
    },
  },
  {
    // Playwright e2e specs — enforces the documented e2e conventions: no .only
    // (no-focused-test), no .skip (no-skipped-test), and no waitForTimeout
    // (no-wait-for-timeout), plus the flat/recommended hygiene set.
    ...pluginPlaywright.configs['flat/recommended'],
    files: ['tests/e2e/**/*.spec.ts'],
    rules: {
      ...pluginPlaywright.configs['flat/recommended'].rules,
      'playwright/no-focused-test': 'error',
      'playwright/no-skipped-test': 'error',
      // Native queries over CSS-attribute selectors: locator('[role=x]') →
      // getByRole('x'), locator('[data-testid=x]') → getByTestId('x'), and the
      // aria-label / title / placeholder / alt forms. The e2e suite still pins
      // structure through data-* and class hooks where the page has no
      // accessible handle (see the root CLAUDE.md e2e convention) — this rule
      // only forbids spelling an ALREADY-accessible query as a CSS selector.
      'playwright/prefer-native-locators': 'error',
      // no-wait-for-timeout: OFF. The suite uses fixed waits deliberately (~36
      // sites — animation/debounce settles) and runs with retries: 0, so flakes
      // surface immediately. Rewriting each to a web-first wait is a separate,
      // risky pass, not a blocker for adopting the plugin.
      'playwright/no-wait-for-timeout': 'off',
      // Conditionals in e2e are sometimes the cleanest way to branch on queried
      // DOM state; {force:true} is occasionally needed to click through a known
      // overlay. Opinion rules, not bug-catchers — off.
      'playwright/no-conditional-in-test': 'off',
      'playwright/no-conditional-expect': 'off',
      'playwright/no-force-option': 'off',
      // describe > test > route-handler nesting is structural here, same as
      // the Vitest describe-nesting exemption above — not a callback pyramid.
      'max-nested-callbacks': 'off',
    },
  },
  {
    // CommonJS modules (.cjs) — `require` IS the module system here, so
    // the ESM-only no-require-imports rule doesn't apply. The file is
    // still linted by every other rule; this just teaches ESLint the
    // module system + Node globals it runs under.
    files: ['**/*.cjs'],
    languageOptions: {
      sourceType: 'commonjs',
      globals: { ...globals.node },
    },
    rules: {
      '@typescript-eslint/no-require-imports': 'off',
    },
  },
)
