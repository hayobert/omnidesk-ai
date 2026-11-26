import { useEffect, useState, type ReactNode } from 'react'
import { EditorContent, useEditor } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import Placeholder from '@tiptap/extension-placeholder'
import TextAlign from '@tiptap/extension-text-align'
import Image from '@tiptap/extension-image'
import { Table } from '@tiptap/extension-table'
import { TableRow } from '@tiptap/extension-table-row'
import { TableCell } from '@tiptap/extension-table-cell'
import { TableHeader } from '@tiptap/extension-table-header'
import { Button, Divider, Input, Modal, Select, Space, Tooltip, Typography, App } from 'antd'
import {
  BoldOutlined,
  ItalicOutlined,
  UnderlineOutlined,
  StrikethroughOutlined,
  OrderedListOutlined,
  UnorderedListOutlined,
  LinkOutlined,
  PictureOutlined,
  AlignLeftOutlined,
  AlignCenterOutlined,
  AlignRightOutlined,
  TableOutlined,
  MinusOutlined,
  RollbackOutlined,
  RedoOutlined,
  CodeOutlined,
  CloseOutlined,
} from '@ant-design/icons'

const { Text, Paragraph } = Typography

type RichTextEditorProps = {
  value?: string
  onChange?: (html: string) => void
  onTextChange?: (text: string) => void
  placeholder?: string
}

// 富文本正文同时派生纯文本，供邮件 multipart/alternative 的 text/plain 部分使用。
// 去掉 ProseMirror 的编辑器内部属性，避免写入邮件正文。
function cleanHTML(html: string): string {
  return html
    .replace(/ class="ProseMirror-selectednode"/g, '')
    .replace(/ contenteditable="false"/g, '')
    .replace(/ draggable="true"/g, '')
}

export function htmlToText(html: string): string {
  const withBreaks = html
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/(p|div|li|h[1-6]|blockquote|tr)>/gi, '\n')
    .replace(/<\/(td|th)>/gi, '\t')
  const doc = new DOMParser().parseFromString(withBreaks, 'text/html')
  return (doc.body.textContent || '').replace(/[ \t]+\n/g, '\n').replace(/\n{3,}/g, '\n\n').trim()
}

function ToolButton({ title, active, disabled, onClick, children }: {
  title: string
  active?: boolean
  disabled?: boolean
  onClick: () => void
  children: ReactNode
}) {
  return <Tooltip title={title}>
    <Button type={active ? 'primary' : 'text'} size="small" disabled={disabled} onClick={onClick}>{children}</Button>
  </Tooltip>
}

export default function RichTextEditor({ value, onChange, onTextChange, placeholder }: RichTextEditorProps) {
const { message } = App.useApp()
  const [imageOpen, setImageOpen] = useState(false)
  const [imageUrl, setImageUrl] = useState('')
  const editor = useEditor({
    extensions: [
      StarterKit,
      Placeholder.configure({ placeholder: placeholder || '输入邮件正文，可设置标题、对齐、图片、列表和链接…' }),
      TextAlign.configure({ types: ['heading', 'paragraph'], defaultAlignment: 'left' }),
      Image.configure({ allowBase64: false, inline: false }),
      Table.configure({ resizable: false }),
      TableRow,
      TableHeader,
      TableCell,
    ],
    content: value || '',
    shouldRerenderOnTransaction: true,
    onUpdate: ({ editor: current }) => {
      const raw = current.getHTML()
      onChange?.(cleanHTML(raw))
      onTextChange?.(htmlToText(raw))
    },
  })

  useEffect(() => {
    if (!editor) return
    if ((value || '') !== cleanHTML(editor.getHTML())) {
      editor.commands.setContent(value || '', { emitUpdate: false })
    }
  }, [editor, value])

  const heading = editor?.isActive('heading', { level: 1 }) ? '1' : editor?.isActive('heading', { level: 2 }) ? '2' : editor?.isActive('heading', { level: 3 }) ? '3' : '0'
  const setLink = () => {
    if (!editor) return
    const previous = editor.getAttributes('link').href as string | undefined
    const input = window.prompt('输入链接地址（留空取消链接）', previous || 'https://')
    if (input === null) return
    const url = input.trim()
    if (!url) {
      editor.chain().focus().extendMarkRange('link').unsetLink().run()
      return
    }
    editor.chain().focus().extendMarkRange('link').setLink({ href: url }).run()
  }
  const insertImage = () => {
    const url = imageUrl.trim()
    if (!url) {
      message.warning('请填写图片地址')
      return
    }
    editor?.chain().focus().setImage({ src: url, alt: '' }).run()
    setImageUrl('')
    setImageOpen(false)
  }

  return <div style={{ border: '1px solid #d9d9d9', borderRadius: 6, overflow: 'hidden' }}>
    <style>{`.ProseMirror table{border-collapse:collapse;width:100%;margin:8px 0}.ProseMirror th,.ProseMirror td{border:1px solid #d9d9d9;padding:6px 8px;vertical-align:top}.ProseMirror img{max-width:100%;height:auto}.ProseMirror blockquote{border-left:3px solid #ddd;padding-left:12px;color:#555}`}</style>
    <div style={{ padding: 6, borderBottom: '1px solid #f0f0f0', background: '#fafafa' }}>
      <Space size={2} wrap>
        <Select size="small" style={{ width: 92 }} value={heading} onChange={(v: string) => {
          if (!editor) return
          if (v === '0') editor.chain().focus().setParagraph().run()
          else editor.chain().focus().setHeading({ level: Number(v) as 1 | 2 | 3 }).run()
        }} options={[
          { value: '0', label: '正文' }, { value: '1', label: '标题 1' }, { value: '2', label: '标题 2' }, { value: '3', label: '标题 3' },
        ]}/>
        <Divider type="vertical"/>
        <ToolButton title="加粗" active={editor?.isActive('bold')} onClick={() => editor?.chain().focus().toggleBold().run()}><BoldOutlined/></ToolButton>
        <ToolButton title="斜体" active={editor?.isActive('italic')} onClick={() => editor?.chain().focus().toggleItalic().run()}><ItalicOutlined/></ToolButton>
        <ToolButton title="下划线" active={editor?.isActive('underline')} onClick={() => editor?.chain().focus().toggleUnderline().run()}><UnderlineOutlined/></ToolButton>
        <ToolButton title="删除线" active={editor?.isActive('strike')} onClick={() => editor?.chain().focus().toggleStrike().run()}><StrikethroughOutlined/></ToolButton>
        <ToolButton title="行内代码" active={editor?.isActive('code')} onClick={() => editor?.chain().focus().toggleCode().run()}><CodeOutlined/></ToolButton>
        <Divider type="vertical"/>
        <ToolButton title="左对齐" active={editor?.isActive({ textAlign: 'left' })} onClick={() => editor?.chain().focus().setTextAlign('left').run()}><AlignLeftOutlined/></ToolButton>
        <ToolButton title="居中" active={editor?.isActive({ textAlign: 'center' })} onClick={() => editor?.chain().focus().setTextAlign('center').run()}><AlignCenterOutlined/></ToolButton>
        <ToolButton title="右对齐" active={editor?.isActive({ textAlign: 'right' })} onClick={() => editor?.chain().focus().setTextAlign('right').run()}><AlignRightOutlined/></ToolButton>
        <Divider type="vertical"/>
        <ToolButton title="有序列表" active={editor?.isActive('orderedList')} onClick={() => editor?.chain().focus().toggleOrderedList().run()}><OrderedListOutlined/></ToolButton>
        <ToolButton title="无序列表" active={editor?.isActive('bulletList')} onClick={() => editor?.chain().focus().toggleBulletList().run()}><UnorderedListOutlined/></ToolButton>
        <ToolButton title="引用" active={editor?.isActive('blockquote')} onClick={() => editor?.chain().focus().toggleBlockquote().run()}><Text>引用</Text></ToolButton>
        <ToolButton title="分割线" onClick={() => editor?.chain().focus().setHorizontalRule().run()}><MinusOutlined/></ToolButton>
        <Divider type="vertical"/>
        <ToolButton title="链接" active={editor?.isActive('link')} onClick={setLink}><LinkOutlined/></ToolButton>
        <ToolButton title="图片（外链地址）" onClick={() => setImageOpen(true)}><PictureOutlined/></ToolButton>
        <ToolButton title="表格" active={editor?.isActive('table')} onClick={() => editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}><TableOutlined/></ToolButton>
        <Divider type="vertical"/>
        <ToolButton title="清除格式" onClick={() => editor?.chain().focus().unsetAllMarks().clearNodes().run()}><CloseOutlined/></ToolButton>
        <ToolButton title="撤销" disabled={!editor?.can().undo()} onClick={() => editor?.chain().focus().undo().run()}><RollbackOutlined/></ToolButton>
        <ToolButton title="重做" disabled={!editor?.can().redo()} onClick={() => editor?.chain().focus().redo().run()}><RedoOutlined/></ToolButton>
      </Space>
    </div>
    <EditorContent editor={editor} style={{ padding: '10px 12px', minHeight: 180, maxHeight: 420, overflow: 'auto' }}/>
    <Modal title="插入图片" open={imageOpen} onCancel={() => { setImageOpen(false); setImageUrl('') }} onOk={insertImage} okText="插入" cancelText="取消">
      <Input value={imageUrl} onChange={e => setImageUrl(e.target.value)} placeholder="https://example.com/banner.png" onPressEnter={insertImage}/>
      <Paragraph type="secondary" style={{ marginTop: 8, marginBottom: 0 }}>邮件客户端通常只显示外链图片，请使用可公开访问的图片地址。</Paragraph>
    </Modal>
  </div>
}
