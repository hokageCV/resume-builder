<script lang="ts" module>
  import { baseKeymap, splitBlock, toggleMark } from 'prosemirror-commands'
  import { history, redo, undo } from 'prosemirror-history'
  import { keymap } from 'prosemirror-keymap'
  import { Schema, type Node as ProseMirrorNode } from 'prosemirror-model'
  import { EditorState } from 'prosemirror-state'
  import { EditorView } from 'prosemirror-view'
  import 'prosemirror-view/style/prosemirror.css'
  import { bulletRuns, type Bullet, type BulletMark, type BulletRun } from './resume'

  const formats = [
    { mark: 'bold', label: 'Bold', key: 'b' },
    { mark: 'italic', label: 'Italic', key: 'i' },
    { mark: 'underline', label: 'Underline', key: 'u' },
  ] as const

  const schema = new Schema({
    nodes: {
      doc: { content: 'paragraph+' },
      paragraph: { content: 'text*', parseDOM: [{ tag: 'p' }], toDOM: () => ['p', 0] },
      text: { group: 'inline' },
    },
    marks: {
      bold: {
        parseDOM: [
          { tag: 'strong' },
          { tag: 'b' },
          { style: 'font-weight', getAttrs: (value) => /^(bold|[5-9]\d\d)$/.test(String(value)) ? null : false },
        ],
        toDOM: () => ['strong', 0],
      },
      italic: {
        parseDOM: [{ tag: 'em' }, { tag: 'i' }, { style: 'font-style=italic' }],
        toDOM: () => ['em', 0],
      },
      underline: {
        parseDOM: [{ tag: 'u' }, { style: 'text-decoration=underline' }, { style: 'text-decoration-line=underline' }],
        toDOM: () => ['u', 0],
      },
    },
  })

  function editorDoc(bullets: Bullet[]): ProseMirrorNode {
    const paragraphs = bullets.map((bullet) => schema.node('paragraph', null,
      bulletRuns(bullet)
        .filter((run) => run.text)
        .map((run) => schema.text(run.text, run.marks?.map((mark) => schema.mark(mark)))),
    ))
    return schema.node('doc', null, paragraphs.length ? paragraphs : [schema.node('paragraph')])
  }

  function readBullets(doc: ProseMirrorNode): BulletRun[][] {
    const bullets: BulletRun[][] = []
    doc.forEach((paragraph) => {
      const runs: BulletRun[] = []
      paragraph.forEach((node) => {
        runs.push({ text: node.text!, marks: node.marks.map((mark) => mark.type.name as BulletMark) })
      })
      bullets.push(runs)
    })
    return bullets
  }
</script>

<script lang="ts">
  import { onMount } from 'svelte'

  let { label, placeholder, initialBullets, onchange }: {
    label: string
    placeholder: string
    initialBullets: Bullet[]
    onchange: (bullets: BulletRun[][]) => void
  } = $props()

  const id = $props.id()
  let host: HTMLDivElement
  let view: EditorView
  let activeMarks = $state<BulletMark[]>([])

  onMount(() => {
    const shortcuts = Object.fromEntries(formats.map(({ key, mark }) => [`Mod-${key}`, toggleMark(schema.marks[mark])]))
    view = new EditorView(host, {
      state: EditorState.create({
        doc: editorDoc(initialBullets),
        plugins: [
          history(),
          keymap({ ...shortcuts, 'Mod-z': undo, 'Mod-Shift-z': redo, 'Mod-y': redo, 'Shift-Enter': splitBlock }),
          keymap(baseKeymap),
        ],
      }),
      attributes: (state) => ({
        role: 'textbox',
        'aria-multiline': 'true',
        'aria-labelledby': `${id}-label`,
        'aria-describedby': `${id}-hint`,
        'aria-placeholder': placeholder,
        'data-placeholder': state.doc.childCount === 1 && !state.doc.textContent ? placeholder : '',
      }),
      dispatchTransaction(transaction) {
        const state = view.state.apply(transaction)
        view.updateState(state)
        const { empty, $from: start, from, to } = state.selection
        activeMarks = formats.map(({ mark }) => mark).filter((mark) => {
          const type = schema.marks[mark]
          return empty ? type.isInSet(state.storedMarks ?? start.marks()) : state.doc.rangeHasMark(from, to, type)
        })
        if (transaction.docChanged) onchange(readBullets(state.doc))
      },
    })
    return () => view.destroy()
  })

  function applyFormat(mark: BulletMark): void {
    toggleMark(schema.marks[mark])(view.state, view.dispatch)
    view.focus()
  }
</script>

<div class="field-label">
  <span id={`${id}-label`}>{label}</span>
  <span class="field-hint" id={`${id}-hint`}>Enter to add a bullet</span>
  <div class="rich-field">
    <div class="format-bar" role="group" aria-label={`${label} formatting`}>
      {#each formats as { mark, label: formatLabel, key }}
        <button
          type="button"
          class={mark}
          aria-label={formatLabel}
          aria-pressed={activeMarks.includes(mark)}
          aria-keyshortcuts={`Control+${key.toUpperCase()} Meta+${key.toUpperCase()}`}
          title={formatLabel}
          onmousedown={(event) => event.preventDefault()}
          onclick={() => applyFormat(mark)}
        >{formatLabel[0]}</button>
      {/each}
    </div>
    <div class="editor-host" bind:this={host}></div>
  </div>
</div>

<style>
  .rich-field {
    margin-top: 8px;
    border: 1px solid var(--line-strong);
    border-radius: 5px;
    background: var(--field);
    transition: border-color .15s, background .15s, box-shadow .15s;
  }

  .rich-field:hover { border-color: var(--accent); }
  .rich-field:focus-within {
    border-color: var(--focus);
    background: var(--field-focus);
    box-shadow: 0 0 0 2px var(--focus-glow);
  }

  .format-bar {
    display: flex;
    gap: 3px;
    padding: 4px 8px;
    border-bottom: 1px solid var(--line);
  }

  .format-bar button {
    width: 30px;
    height: 28px;
    padding: 0;
    border: 1px solid transparent;
    border-radius: 4px;
    background: transparent;
    color: var(--text-soft);
    font-size: 14px;
    cursor: pointer;
  }

  .format-bar button:hover, .format-bar button[aria-pressed="true"] {
    background: var(--surface-hover);
    color: var(--text);
  }

  .format-bar button[aria-pressed="true"] {
    border-color: var(--line-strong);
    color: var(--accent);
  }

  .format-bar button:focus-visible { outline: 1px solid var(--focus); }
  .bold { font-weight: 700; }
  .italic { font-style: italic; }
  .underline { text-decoration: underline; }

  .editor-host :global(.ProseMirror) {
    min-height: 96px;
    padding: 12px;
    padding-inline-start: 28px;
    outline: 0;
    color: var(--text);
    caret-color: var(--text);
    font-size: 13px;
    line-height: 1.6;
  }

  .editor-host :global(.ProseMirror > p) {
    position: relative;
    margin: 0;
  }

  .editor-host :global(.ProseMirror > p + p) { margin-top: 4px; }

  .editor-host :global(.ProseMirror > p)::before {
    position: absolute;
    inset-block-start: .5lh;
    inset-inline-end: 100%;
    margin-inline-end: 10px;
    width: 4px;
    height: 4px;
    transform: translateY(-50%);
    border-radius: 50%;
    background: currentColor;
    content: "";
    pointer-events: none;
  }

  .editor-host :global(.ProseMirror[data-placeholder]:not([data-placeholder=""]))::before {
    position: absolute;
    content: attr(data-placeholder);
    color: var(--placeholder);
    pointer-events: none;
  }
</style>
