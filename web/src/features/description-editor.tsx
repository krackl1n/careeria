"use client";
import { isPage } from "@/domain/vacancy-page";
import { useAppUi } from "@/components/providers";
import { useEffect, useState } from "react";
import { EditorContent, useEditor } from "@tiptap/react";
import StarterKit from "@tiptap/starter-kit";
import {
  Bold,
  Italic,
  Heading2,
  Heading3,
  List,
  ListOrdered,
  Quote,
  Undo2,
  Redo2,
  Minus,
  Code2,
  FileText,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import {
  Dialog,
  DialogContent,
  DialogTitle,
  DialogDescription,
  DialogTrigger,
} from "@/components/ui/dialog";
import { VacancyDescription } from "@/components/vacancy-description";
import {
  descriptionContent,
  maxDescription,
  sampleDescription,
} from "@/domain/vacancy-content";

export function DescriptionEditor({
  value,
  onChange,
}: {
  value: string;
  onChange: (value: string) => void;
}) {
  const [mode, setMode] = useState("edit");
  const [open, setOpen] = useState(false);
  const [source, setSource] = useState("");
  const { notify } = useAppUi();
  const page = isPage(value);
  const content = descriptionContent(value);
  const editor = useEditor({
    immediatelyRender: false,
    shouldRerenderOnTransaction: true,
    extensions: [
      StarterKit.configure({
        link: false,
        codeBlock: false,
        heading: { levels: [2, 3] },
      }),
    ],
    content: page ? "" : content.html,
    editorProps: {
      attributes: {
        class: "job-copy min-h-60 p-4 outline-none",
        "aria-label": "Описание вакансии",
        role: "textbox",
        "aria-multiline": "true",
        id: "field-description",
      },
      transformPastedHTML: (html) =>
        descriptionContent("<div>" + html + "</div>", true).html,
    },
    onUpdate: ({ editor }) => onChange(editor.getHTML()),
  });
  useEffect(() => {
    if (
      !page &&
      editor &&
      !editor.isDestroyed &&
      editor.getHTML() !== value &&
      !editor.isFocused
    )
      editor.commands.setContent(descriptionContent(value).html, {
        emitUpdate: false,
      });
  }, [value, editor, page]);
  const controls = editor
    ? [
        {
          name: "Подзаголовок",
          icon: Heading2,
          active: editor.isActive("heading", { level: 2 }),
          run: () => editor.chain().focus().toggleHeading({ level: 2 }).run(),
        },
        {
          name: "Малый подзаголовок",
          icon: Heading3,
          active: editor.isActive("heading", { level: 3 }),
          run: () => editor.chain().focus().toggleHeading({ level: 3 }).run(),
        },
        {
          name: "Полужирный",
          icon: Bold,
          active: editor.isActive("bold"),
          run: () => editor.chain().focus().toggleBold().run(),
        },
        {
          name: "Курсив",
          icon: Italic,
          active: editor.isActive("italic"),
          run: () => editor.chain().focus().toggleItalic().run(),
        },
        {
          name: "Маркированный список",
          icon: List,
          active: editor.isActive("bulletList"),
          run: () => editor.chain().focus().toggleBulletList().run(),
        },
        {
          name: "Нумерованный список",
          icon: ListOrdered,
          active: editor.isActive("orderedList"),
          run: () => editor.chain().focus().toggleOrderedList().run(),
        },
        {
          name: "Выделенный блок",
          icon: Quote,
          active: editor.isActive("blockquote"),
          run: () => editor.chain().focus().toggleBlockquote().run(),
        },
        {
          name: "Разделитель",
          icon: Minus,
          run: () => editor.chain().focus().setHorizontalRule().run(),
        },
        {
          name: "Отменить",
          icon: Undo2,
          run: () => editor.chain().focus().undo().run(),
          disabled: !editor.can().undo(),
        },
        {
          name: "Вернуть",
          icon: Redo2,
          run: () => editor.chain().focus().redo().run(),
          disabled: !editor.can().redo(),
        },
      ]
    : [];
  const imported = descriptionContent(source, true);
  return (
    <Tabs value={mode} onValueChange={setMode}>
      <div className="flex flex-wrap items-center justify-between gap-2">
        <TabsList>
          <TabsTrigger value="edit">
            {page ? "HTML-страница" : "Текст"}
          </TabsTrigger>
          <TabsTrigger value="preview">Предпросмотр</TabsTrigger>
        </TabsList>
        <div className="flex gap-1">
          <Button
            variant="ghost"
            size="sm"
            type="button"
            disabled={!editor || page}
            onClick={() => {
              if (editor) {
                editor
                  .chain()
                  .focus("end")
                  .insertContent(sampleDescription)
                  .run();
                setMode("edit");
              }
            }}
          >
            <FileText />
            Добавить пример
          </Button>
          <Dialog
            open={open}
            onOpenChange={(v) => {
              if (v) setSource(page ? value : content.html);
              setOpen(v);
            }}
          >
            <DialogTrigger asChild>
              <Button type="button" variant="outline" size="sm">
                <Code2 />
                HTML
              </Button>
            </DialogTrigger>
            <DialogContent className="max-h-[90dvh] overflow-auto sm:max-w-2xl">
              <DialogTitle>Оформление вакансии</DialogTitle>
              <DialogDescription>
                Для собственной страницы начните с &lt;!doctype html&gt;.
                Доступны CSS, фото и видео по HTTPS. Скрипты, формы и переходы
                запрещены. Для метки офиса добавьте к разделу
                data-office=&quot;Адрес&quot;, data-lat=&quot;55.79&quot; и
                data-lon=&quot;49.12&quot;. Фрагменты без документа откроются в
                текстовом редакторе.
              </DialogDescription>
              <Button
                variant="outline"
                type="button"
                onClick={async () => {
                  try {
                    const r = await fetch("/job-template.html");
                    if (!r.ok) throw Error();
                    setSource(await r.text());
                  } catch {
                    notify("Не удалось загрузить шаблон", "error");
                  }
                }}
              >
                Открыть шаблон страницы
              </Button>
              <Textarea
                aria-label="HTML описания"
                className="min-h-44 font-mono text-sm"
                value={source}
                maxLength={maxDescription}
                onChange={(event) => setSource(event.target.value)}
              />
              <div className="max-h-60 overflow-auto rounded-lg border p-4">
                <VacancyDescription value={imported.html} />
              </div>
              <Button
                type="button"
                disabled={
                  !editor ||
                  !imported.text ||
                  imported.html.length > maxDescription
                }
                onClick={() => {
                  if (isPage(source)) {
                    onChange(imported.html);
                  } else {
                    editor?.commands.setContent(imported.html);
                    onChange(editor?.getHTML() ?? imported.html);
                  }
                  setMode("edit");
                  setOpen(false);
                }}
              >
                Применить оформление
              </Button>
            </DialogContent>
          </Dialog>
        </div>
      </div>
      <TabsContent
        forceMount
        value="edit"
        className="rounded-lg border bg-background focus-within:ring-2 focus-within:ring-ring data-[state=inactive]:hidden"
      >
        {page ? (
          <Textarea
            aria-label="Исходный код страницы"
            className="min-h-80 font-mono text-xs"
            value={value}
            maxLength={maxDescription}
            onChange={(e) => onChange(e.target.value)}
          />
        ) : (
          <>
            <div
              role="group"
              aria-label="Форматирование"
              className="flex flex-wrap gap-1 border-b p-1.5"
            >
              {controls.map(({ name, icon: Icon, active, run, disabled }) => (
                <Button
                  type="button"
                  key={name}
                  title={name}
                  aria-label={name}
                  aria-pressed={active}
                  disabled={disabled}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={run}
                  variant={active ? "secondary" : "ghost"}
                  size="icon"
                  className="size-8"
                >
                  <Icon />
                </Button>
              ))}
            </div>
            <EditorContent editor={editor} />
          </>
        )}
      </TabsContent>
      <TabsContent
        value="preview"
        className="min-h-60 rounded-lg border bg-background p-4"
      >
        {content.text ? (
          <VacancyDescription value={value} />
        ) : (
          <p className="text-sm text-muted-foreground">
            Здесь появится описание вакансии.
          </p>
        )}
      </TabsContent>
      <p className="mt-2 text-xs text-muted-foreground">
        {value.length > maxDescription
          ? "Сократите текст или уберите часть форматирования"
          : content.length < 50
            ? "До публикации осталось символов · " + (50 - content.length)
            : "Символов в описании · " + content.length}
      </p>
    </Tabs>
  );
}
