import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import test from 'node:test'

const source = readFileSync(new URL('./KnowledgeBaseEditorModal.vue', import.meta.url), 'utf8')

test('editing a knowledge base closes the editor after a successful save', () => {
  assert.match(source, /emit\('success', kbId\)\s*handleClose\(\)/)
})

test('the first successful create stays open for follow-up configuration', () => {
  const createBranch = source.match(
    /if \(editorMode\.value === 'create'\) \{([\s\S]*?)^\s{4}\} else \{/m
  )?.[1]

  assert.ok(createBranch, 'expected to find the create branch')
  assert.doesNotMatch(createBranch, /handleClose\(\)/)
  assert.match(createBranch, /savedKbId\.value = createdKbId/)
})

test('save button labels distinguish create from save-and-close', () => {
  assert.match(
    source,
    /const saveButtonLabel = computed\(\(\) =>\s*editorMode\.value === 'create'\s*\? t\('knowledgeEditor\.buttons\.create'\)\s*: t\('knowledgeEditor\.buttons\.saveAndClose'\)\s*\)/
  )
})

test('shows a post-create hint after the first successful save', () => {
  assert.match(source, /const isPostCreateSession = computed\(\(\) => !!savedKbId\.value\)/)
  assert.match(source, /settings-footer-note/)
  assert.match(source, /knowledgeEditor\.postCreateHint\.followUpDesc/)
})

test('create mode seeds the full default image actions table', () => {
  // Regression: an empty imageActions in initFormData made the attribute panel
  // read `undefined.ocr.on` the moment the attribute switch was turned on in the
  // create dialog, crashing the modal.
  const initBlock = source.match(/const initFormData[\s\S]*?imageActions: ([^,]+),/)?.[1]
  assert.ok(initBlock, 'expected to find imageActions in initFormData')
  assert.match(initBlock, /mergeImageActions\(\)/)
})

test('edit mode forwards image_processing_config in the update payload', () => {
  // Regression: the edit branch built data.image_processing_config but never
  // put it into updateConfig, so KB-editor changes to the image classification
  // settings were silently dropped (create worked, later edits did not).
  const editBranch = source.match(
    /(\/\/ 编辑模式：分别更新基本信息[\s\S]*?await updateKnowledgeBase\(kbId, \{)/
  )?.[1]
  assert.ok(editBranch, 'expected to find the edit-mode update block')
  assert.match(editBranch, /if \(data\.image_processing_config\) \{\s*updateConfig\.image_processing_config = data\.image_processing_config\s*\}/)
})

test('Wiki auto-generation setting defaults on, loads from the KB, and is submitted', () => {
  assert.match(source, /autoGenerate: true/)
  assert.match(source, /autoGenerate: kb\.wiki_config\?\.auto_generate \?\? true/)
  assert.match(source, /auto_generate: formData\.value\.wikiConfig\?\.autoGenerate \?\? true/)
  assert.match(source, /auto_generate: formData\.value\.wikiConfig\.autoGenerate \?\? true/)
  assert.match(source, /knowledgeEditor\.wiki\.autoGenerateLabel/)
  assert.match(source, /knowledgeEditor\.wiki\.autoGenerateTip/)
})

test('edit mode loads and submits the per-knowledge-base style profile config', () => {
  // The style manual prompt and title are per-KB settings: they must be read
  // from the response, submitted with the update, and editable in the card.
  assert.match(source, /style_profile_config\?\.prompt \|\| ''/)
  assert.match(source, /style_profile_config\?\.title \|\| ''/)
  assert.match(source, /data\.style_profile_config = \{/)
  assert.match(source, /updateConfig\.style_profile_config = data\.style_profile_config/)
  assert.match(source, /v-model="formData\.styleProfileConfig\.prompt"/)
  assert.match(source, /handleFillStyleProfileDefaults/)
  assert.match(source, /getStyleProfileDefaults/)
})

test('style profile prompt templates load, save, and delete from the editor', () => {
  assert.match(source, /listStyleProfileTemplates\(kbId\)/)
  assert.match(source, /saveStyleProfileTemplate\(kbId, \{ name, prompt \}\)/)
  assert.match(source, /deleteStyleProfileTemplate\(kbId, template\.id\)/)
  assert.match(source, /handleSelectStyleProfileTemplate/)
  assert.match(source, /v-model="styleProfileTemplateName"/)
})

test('generation sends the unsaved editor prompt and title', () => {
  assert.match(source, /generateKnowledgeBaseStyleProfile\(kbId, \{/)
  assert.match(source, /prompt: formData\.value\?\.styleProfileConfig\.prompt \|\| ''/)
  assert.match(source, /title: formData\.value\?\.styleProfileConfig\.title \|\| ''/)
})
