import { notFound } from "next/navigation";
import { PublicHeader } from "@/components/public-header";
import { Operator } from "@/components/legal-footer";
import { documents, revision } from "@/domain/legal";

export default async function DocumentPage({
  params,
}: {
  params: Promise<{ document: string }>;
}) {
  const { document } = await params;
  if (!Object.hasOwn(documents, document)) notFound();
  const doc = documents[document as keyof typeof documents];
  return (
    <>
      <PublicHeader />
      <main className="mx-auto max-w-3xl space-y-6 px-4 py-10 sm:px-6">
        <h1 className="text-2xl font-semibold">{doc.title}</h1>
        <p className="text-sm text-slate-500">
          Редакция от {revision.split("-").reverse().join(".")}
        </p>
        <Operator />
        {doc.sections.map(([title, body]) => (
          <section key={title}>
            <h2 className="mb-2 text-lg font-semibold">{title}</h2>
            <p className="leading-7">{body}</p>
          </section>
        ))}
      </main>
    </>
  );
}
