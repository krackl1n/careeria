import { Application } from "@/features/application";
export default function ApplicationPage({
  params,
}: {
  params: { id: string };
}) {
  return <Application id={params.id} />;
}
