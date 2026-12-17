import { Chat } from "@/features/chat";
export default function Messages() {
  return (
    <div className="mx-auto max-w-6xl">
      <h1 className="mb-5 text-2xl font-bold">Сообщения</h1>
      <Chat />
    </div>
  );
}
