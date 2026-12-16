<script setup lang="ts">
import { ref, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { api } from '@/api'
import { useEditor, EditorContent } from '@tiptap/vue-3'
import StarterKit from '@tiptap/starter-kit'
import Link from '@tiptap/extension-link'
import Underline from '@tiptap/extension-underline'
import { TextStyle, FontSize } from '@tiptap/extension-text-style'

const auth = useAuthStore()

const content = ref('')
const editorName = ref('')
const updatedAt = ref('')
const loading = ref(true)
const saving = ref(false)
const editing = ref(false)
const error = ref('')
const saved = ref(false)

const canEdit = auth.isAdmin || auth.isScribbler

const presetFontSizes = [
  { title: '8 pt', value: '8pt' },
  { title: '10 pt', value: '10pt' },
  { title: '11 pt', value: '11pt' },
  { title: '12 pt', value: '12pt' },
  { title: '14 pt', value: '14pt' },
  { title: '16 pt', value: '16pt' },
  { title: '18 pt', value: '18pt' },
  { title: '24 pt', value: '24pt' },
  { title: '36 pt', value: '36pt' },
]

const activeFontSize = ref<string | null>(null)

const presetPtValues = [8, 10, 11, 12, 14, 16, 18, 24, 36]

function cssToNearestPt(raw: string): string {
  let pt: number | null = null
  const pxMatch = raw.match(/^([\d.]+)\s*px$/i)
  if (pxMatch?.[1]) pt = parseFloat(pxMatch[1]) * 0.75
  const ptMatch = raw.match(/^([\d.]+)\s*pt$/i)
  if (ptMatch?.[1]) pt = parseFloat(ptMatch[1])
  const remMatch = raw.match(/^([\d.]+)\s*r?em$/i)
  if (remMatch?.[1]) pt = parseFloat(remMatch[1]) * 12
  if (pt == null) return raw
  const nearest = presetPtValues.reduce((a, b) => Math.abs(b - pt!) < Math.abs(a - pt!) ? b : a)
  return `${nearest}pt`
}

function normalizeFontSizesInHtml(html: string): string {
  return html.replace(/font-size:\s*([^;"]+)/gi, (_, size) => {
    return `font-size: ${cssToNearestPt(size.trim())}`
  })
}

const editor = useEditor({
  extensions: [
    StarterKit,
    Underline,
    Link.configure({ openOnClick: false }),
    TextStyle,
    FontSize,
  ],
  editable: false,
  content: '',
  editorProps: {
    transformPastedHTML(html) {
      return normalizeFontSizesInHtml(html)
    },
  },
  onSelectionUpdate({ editor: e }) {
    activeFontSize.value = e.getAttributes('textStyle').fontSize || null
  },
  onTransaction({ editor: e }) {
    activeFontSize.value = e.getAttributes('textStyle').fontSize || null
  },
})

function setFontSize(size: string) {
  if (!editor.value) return
  if (size) {
    editor.value.chain().focus().setFontSize(size).run()
  } else {
    editor.value.chain().focus().unsetFontSize().run()
  }
}

async function loadRules() {
  loading.value = true
  try {
    const { data } = await api.get('/rules', {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    content.value = data.content || ''
    editorName.value = data.editor_name || ''
    updatedAt.value = data.updated_at || ''
    editor.value?.commands.setContent(content.value)
  } catch {
    error.value = 'Statuten konnten nicht geladen werden.'
  } finally {
    loading.value = false
  }
}

function startEditing() {
  editing.value = true
  editor.value?.setEditable(true)
  editor.value?.commands.focus()
}

function cancelEditing() {
  editing.value = false
  editor.value?.setEditable(false)
  editor.value?.commands.setContent(content.value)
}

async function saveRules() {
  saving.value = true
  error.value = ''
  try {
    const html = editor.value?.getHTML() || ''
    const { data } = await api.put('/rules', { content: html }, {
      headers: { Authorization: `Bearer ${auth.token}` },
    })
    content.value = data.content
    editorName.value = data.editor_name || ''
    updatedAt.value = data.updated_at || ''
    editing.value = false
    editor.value?.setEditable(false)
    saved.value = true
    setTimeout(() => { saved.value = false }, 2000)
  } catch {
    error.value = 'Statuten konnten nicht gespeichert werden.'
  } finally {
    saving.value = false
  }
}

function formatDate(dateStr: string) {
  if (!dateStr) return ''
  return new Date(dateStr).toLocaleDateString('de-DE', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

const toolbarEl = ref<HTMLElement | null>(null)
const toolbarTop = ref<number | null>(null)

function updateToolbarPosition() {
  const vv = window.visualViewport
  if (!vv || !editing.value) {
    toolbarTop.value = null
    return
  }
  // offsetTop accounts for the page being scrolled behind the keyboard
  toolbarTop.value = vv.offsetTop
}

function setupViewportListeners() {
  const vv = window.visualViewport
  if (!vv) return
  vv.addEventListener('resize', updateToolbarPosition)
  vv.addEventListener('scroll', updateToolbarPosition)
}

function teardownViewportListeners() {
  const vv = window.visualViewport
  if (!vv) return
  vv.removeEventListener('resize', updateToolbarPosition)
  vv.removeEventListener('scroll', updateToolbarPosition)
}

watch(editing, (val) => {
  if (val) {
    nextTick(() => setupViewportListeners())
  } else {
    teardownViewportListeners()
    toolbarTop.value = null
  }
})

onMounted(loadRules)

onBeforeUnmount(() => {
  teardownViewportListeners()
  editor.value?.destroy()
})
</script>

<template>
  <div>
    <div class="d-flex justify-space-between align-center mb-4 flex-wrap ga-2">
      <h2 class="text-h5 font-weight-bold">Statuten</h2>
      <v-btn v-if="canEdit && !editing" prepend-icon="mdi-pencil" @click="startEditing">
        Bearbeiten
      </v-btn>
    </div>

    <v-alert v-if="error" type="error" density="compact" closable class="mb-4" @click:close="error = ''">
      {{ error }}
    </v-alert>

    <v-alert v-if="saved" type="success" density="compact" class="mb-4">
      Statuten gespeichert.
    </v-alert>

    <div v-if="loading" class="text-center text-medium-emphasis pa-8">Laden...</div>

    <template v-else>
      <!-- Floating Toolbar -->
      <v-card
        v-if="editing"
        ref="toolbarEl"
        class="editor-toolbar pa-2"
        elevation="4"
        :style="toolbarTop != null ? { top: toolbarTop + 'px' } : {}"
      >
        <div class="d-flex flex-wrap align-center ga-1">
          <v-btn
            icon="mdi-format-bold"
            size="small"
            :variant="editor?.isActive('bold') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleBold().run()"
          />
          <v-btn
            icon="mdi-format-italic"
            size="small"
            :variant="editor?.isActive('italic') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleItalic().run()"
          />
          <v-btn
            icon="mdi-format-underline"
            size="small"
            :variant="editor?.isActive('underline') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleUnderline().run()"
          />
          <v-btn
            icon="mdi-format-strikethrough"
            size="small"
            :variant="editor?.isActive('strike') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleStrike().run()"
          />
          <v-divider vertical class="mx-1" />
          <v-btn
            icon="mdi-format-header-1"
            size="small"
            :variant="editor?.isActive('heading', { level: 1 }) ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleHeading({ level: 1 }).run()"
          />
          <v-btn
            icon="mdi-format-header-2"
            size="small"
            :variant="editor?.isActive('heading', { level: 2 }) ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleHeading({ level: 2 }).run()"
          />
          <v-btn
            icon="mdi-format-header-3"
            size="small"
            :variant="editor?.isActive('heading', { level: 3 }) ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleHeading({ level: 3 }).run()"
          />
          <v-divider vertical class="mx-1" />
          <v-select
            :model-value="activeFontSize"
            :items="presetFontSizes"
            placeholder="Größe"
            hide-details
            density="compact"
            variant="outlined"
            class="font-size-select"
            @update:model-value="setFontSize($event || '')"
          />
          <v-divider vertical class="mx-1" />
          <v-btn
            icon="mdi-format-list-bulleted"
            size="small"
            :variant="editor?.isActive('bulletList') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleBulletList().run()"
          />
          <v-btn
            icon="mdi-format-list-numbered"
            size="small"
            :variant="editor?.isActive('orderedList') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleOrderedList().run()"
          />
          <v-divider vertical class="mx-1" />
          <v-btn
            icon="mdi-format-quote-close"
            size="small"
            :variant="editor?.isActive('blockquote') ? 'flat' : 'text'"
            @click="editor?.chain().focus().toggleBlockquote().run()"
          />
          <v-btn
            icon="mdi-minus"
            size="small"
            variant="text"
            @click="editor?.chain().focus().setHorizontalRule().run()"
          />
          <v-btn
            icon="mdi-undo"
            size="small"
            variant="text"
            :disabled="!editor?.can().undo()"
            @click="editor?.chain().focus().undo().run()"
          />
          <v-btn
            icon="mdi-redo"
            size="small"
            variant="text"
            :disabled="!editor?.can().redo()"
            @click="editor?.chain().focus().redo().run()"
          />
          <v-spacer />
          <v-btn color="primary" size="small" prepend-icon="mdi-content-save" :loading="saving" @click="saveRules">
            Speichern
          </v-btn>
          <v-btn size="small" variant="text" @click="cancelEditing">Abbrechen</v-btn>
        </div>
      </v-card>

      <!-- Editor -->
      <v-card class="pa-4 pa-md-6">
        <editor-content :editor="editor" class="tiptap-content" />
        <div v-if="!content && !editing" class="text-medium-emphasis text-center pa-4">
          Noch keine Statuten vorhanden.
        </div>
      </v-card>

      <!-- Last edited info -->
      <div v-if="editorName && updatedAt" class="text-caption text-medium-emphasis mt-2">
        Zuletzt bearbeitet von {{ editorName }} am {{ formatDate(updatedAt) }}
      </div>
    </template>
  </div>
</template>

<style>
.editor-toolbar {
  position: sticky;
  top: 0;
  z-index: 10;
  margin-bottom: 8px;
  background: rgb(var(--v-theme-surface-variant)) !important;
}

.font-size-select {
  max-width: 110px;
  min-width: 90px;
}

.tiptap-content .tiptap {
  outline: none;
  min-height: 200px;
}

.tiptap-content .tiptap h1 {
  font-size: 1.75rem;
  font-weight: 700;
  margin-bottom: 0.5rem;
}

.tiptap-content .tiptap h2 {
  font-size: 1.4rem;
  font-weight: 600;
  margin-bottom: 0.5rem;
}

.tiptap-content .tiptap h3 {
  font-size: 1.15rem;
  font-weight: 600;
  margin-bottom: 0.5rem;
}

.tiptap-content .tiptap p {
  margin-bottom: 0.75rem;
}

.tiptap-content .tiptap ul,
.tiptap-content .tiptap ol {
  padding-left: 1.5rem;
  margin-bottom: 0.75rem;
}

.tiptap-content .tiptap blockquote {
  border-left: 3px solid rgba(var(--v-theme-on-surface), 0.2);
  padding-left: 1rem;
  margin-left: 0;
  margin-bottom: 0.75rem;
  font-style: italic;
}

.tiptap-content .tiptap hr {
  border: none;
  border-top: 1px solid rgba(var(--v-theme-on-surface), 0.1);
  margin: 1rem 0;
}

.tiptap-content .tiptap a {
  color: rgb(var(--v-theme-primary));
  text-decoration: underline;
}
</style>
