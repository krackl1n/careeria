"use client";
import { useState } from "react";
import { useRouter } from "next/navigation";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { MessageSquarePlus } from "lucide-react";
import { useSessionQuery } from "@/components/providers";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogTrigger,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Textarea } from "@/components/ui/textarea";
import { getRoleDefaultPath } from "@/lib/utils";
import { bffFetch } from "@/lib/bff-client";
import type { CandidateProfile } from "@/domain/types";

export function ContactCandidate({
  candidate,
}: {
  candidate: CandidateProfile;
}) {
  const { data: session } = useSessionQuery();
  const user = session?.user;
  const router = useRouter();
  const qc = useQueryClient();
  const [body, setBody] = useState("");
  const [open, setOpen] = useState(false);
  const send = useMutation({
    mutationFn: () =>
      bffFetch<{ conversationId: string }>("/api/bff/conversations", {
        method: "POST",
        json: { candidateId: candidate.candidateId, body: body.trim() },
      }),
    onSuccess: ({ conversationId }) => {
      setOpen(false);
      setBody("");
      void qc.invalidateQueries({ queryKey: ["bff", "conversations"] });
      if (user)
        router.push(
          "/" +
            getRoleDefaultPath(user.role).split("/")[1] +
            "/messages?conversation=" +
            encodeURIComponent(conversationId),
        );
    },
  });
  if (!user?.companyId || user.role === "CANDIDATE") return null;
  return (
    <Dialog
      open={open}
      onOpenChange={(v) => {
        if (!send.isPending) {
          send.reset();
          setOpen(v);
        }
      }}
    >
      <DialogTrigger asChild>
        <Button>
          <MessageSquarePlus />
          Написать кандидату
        </Button>
      </DialogTrigger>
      <DialogContent>
        <DialogTitle>Новое сообщение</DialogTitle>
        <DialogDescription>Кому — {candidate.displayName}</DialogDescription>
        <form
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault();
            if (body.trim() && !send.isPending) send.mutate();
          }}
        >
          <Textarea
            autoFocus
            aria-label="Сообщение"
            rows={6}
            required
            maxLength={4000}
            placeholder="Представьтесь и расскажите о вакансии"
            value={body}
            onChange={(e) => setBody(e.target.value)}
          />
          {send.error && (
            <p role="alert" className="text-sm text-destructive">
              {send.error.message}
            </p>
          )}
          <Button disabled={!body.trim() || send.isPending}>Отправить</Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
