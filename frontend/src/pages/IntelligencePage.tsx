import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { MessageSquarePlus, SendHorizonal, ShieldAlert, Sparkles } from "lucide-react";
import { Button, Card, Input, PageHeader } from "../components/ui";
import { ErrorState, LoadingState } from "../components/states";
import { useAskQuestion, useConversation, useConversations } from "../hooks/queries";
import type { AiAnswer, ConversationMessage } from "../lib/types";

type Turn = { role: "user"; text: string } | { role: "assistant"; answer: AiAnswer };

function toTurns(msgs: ConversationMessage[] | undefined): Turn[] {
  if (!msgs) return [];
  return msgs.map((m): Turn => {
    if (m.role === "user") {
      const c = m.content as { text?: string };
      return { role: "user", text: c.text ?? "" };
    }
    return { role: "assistant", answer: m.content as AiAnswer };
  });
}

const SUGGESTIONS = [
  "what are the biggest operational bottlenecks?",
  "which departments resolve slowest?",
  "how many work items are open right now?",
];

export function IntelligencePage() {
  const convs = useConversations();
  const [activeId, setActiveId] = useState<string>();
  const detail = useConversation(activeId);
  const ask = useAskQuestion();
  const [input, setInput] = useState("");
  const [pending, setPending] = useState<Turn[]>([]); // optimistic thread tail
  const bottomRef = useRef<HTMLDivElement>(null);

  const history = toTurns(detail.data?.data.messages);
  const thread = [...history, ...pending];

  // Once the server copy of the thread lands, the optimistic tail is
  // redundant — drop it (both turns were persisted by the query call).
  useEffect(() => {
    if (detail.data && pending.length > 0) setPending([]);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [detail.data]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [thread.length, ask.isPending]);

  const submit = async (text?: string) => {
    const question = (text ?? input).trim();
    if (!question || ask.isPending) return;
    setInput("");
    setPending((p) => [...p, { role: "user", text: question }]);
    try {
      const answer = await ask.mutateAsync({ question, conversation_id: activeId });
      if (!activeId) setActiveId(answer.conversation_id);
      setPending((p) => [...p, { role: "assistant", answer }]);
    } catch {
      setPending((p) => p.slice(0, -1)); // drop the optimistic question on failure
    }
  };

  return (
    <div className="flex h-full gap-6">
      {/* Conversation list */}
      <aside className="w-60 shrink-0 space-y-1 overflow-y-auto">
        <Button
          variant="secondary"
          className="mb-3 w-full"
          onClick={() => { setActiveId(undefined); setPending([]); }}
        >
          <MessageSquarePlus className="size-4" aria-hidden /> New conversation
        </Button>
        {convs.isLoading && <LoadingState />}
        {(convs.data?.data ?? []).map((c) => (
          <button
            key={c.id}
            onClick={() => { setActiveId(c.id); setPending([]); }}
            className={`w-full rounded-md px-3 py-2 text-left text-sm transition-colors ${
              c.id === activeId
                ? "bg-surface-3 font-medium text-fg"
                : "text-fg-2 hover:bg-surface-2 hover:text-fg"
            }`}
          >
            {c.title || "Untitled"}
          </button>
        ))}
      </aside>

      {/* Chat thread */}
      <section className="flex min-w-0 flex-1 flex-col">
        <PageHeader
          title="AI Analyst"
          description="Ask analytical questions — every figure comes from the platform's metric tools, never invented."
        />

        <div className="mt-4 flex-1 space-y-4 overflow-y-auto rounded-[10px] border border-line bg-surface p-4">
          {detail.isLoading && <LoadingState label="Loading conversation" />}
          {detail.error && <ErrorState error={detail.error} />}
          {thread.length === 0 && !detail.isLoading && (
            <div className="flex h-full flex-col items-center justify-center gap-4 text-fg-3">
              <Sparkles className="size-7 text-insight" aria-hidden />
              <p className="text-sm">Try one of these:</p>
              <div className="flex flex-wrap justify-center gap-2">
                {SUGGESTIONS.map((s) => (
                  <button
                    key={s}
                    onClick={() => void submit(s)}
                    className="rounded-full border border-line bg-surface-2 px-3 py-1.5 text-xs text-fg-2 transition-colors hover:bg-surface-3 hover:text-fg"
                  >
                    {s}
                  </button>
                ))}
              </div>
            </div>
          )}
          {thread.map((t, i) =>
            t.role === "user" ? (
              <div key={i} className="flex justify-end">
                <div className="max-w-[70%] rounded-2xl bg-people/15 px-4 py-2 text-sm text-fg">
                  {t.text}
                </div>
              </div>
            ) : (
              <AssistantTurn key={i} answer={t.answer} />
            ),
          )}
          {ask.isPending && (
            <div className="space-y-2" role="status" aria-label="Analysing">
              <div className="skeleton h-4 w-2/3" />
              <div className="skeleton h-4 w-1/2" />
            </div>
          )}
          <div ref={bottomRef} />
        </div>

        <form
          className="mt-3 flex gap-2"
          onSubmit={(e) => { e.preventDefault(); void submit(); }}
        >
          <Input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Ask about issues, pull requests, requests, departments…"
            className="flex-1"
          />
          <Button type="submit" disabled={!input.trim() || ask.isPending}>
            <SendHorizonal className="size-4" aria-hidden /> Ask
          </Button>
        </form>
      </section>
    </div>
  );
}

function AssistantTurn({ answer }: { answer: AiAnswer }) {
  if (answer.refused) {
    return (
      <div className="flex justify-start">
        <div className="flex max-w-[80%] items-start gap-2 rounded-[10px] border border-warn/40 bg-warn/10 p-4 text-sm">
          <ShieldAlert className="mt-0.5 size-4 shrink-0 text-warn" aria-hidden />
          <span>{answer.refusal_reason || answer.answer}</span>
        </div>
      </div>
    );
  }
  return (
    <div className="flex justify-start">
      <Card className="max-w-[85%] space-y-3 p-4">
        <p className="text-sm">{answer.answer}</p>

        {answer.figures.length > 0 && (
          <div className="flex flex-wrap gap-2">
            {answer.figures.map((f, i) => (
              <div key={i} className="rounded-md bg-surface-2 px-3 py-1.5 text-xs">
                <span className="text-fg-3">{f.label.replace(/_/g, " ")}</span>{" "}
                <span className="font-mono font-semibold tabular-nums text-fg">{String(f.value ?? "—")}</span>{" "}
                {f.unit && <span className="text-fg-3">{f.unit}</span>}
              </div>
            ))}
          </div>
        )}

        {answer.interpretation && (
          <p className="border-l-2 border-line pl-3 text-sm italic text-fg-2">
            <span className="font-medium not-italic">Possible interpretation: </span>
            {answer.interpretation}
          </p>
        )}

        {answer.evidence.length > 0 && (
          <details className="text-xs text-fg-3">
            <summary className="cursor-pointer font-medium">Evidence</summary>
            <ul className="mt-1 space-y-1">
              {answer.evidence.map((e, i) => (
                <li key={i}>
                  <code className="text-fg-2">{e.tool}</code> · {e.metric_keys.join(", ") || "—"} ·{" "}
                  {new Date(e.reporting_period.from).toLocaleDateString()} →{" "}
                  {new Date(e.reporting_period.to).toLocaleDateString()} · {e.source}
                </li>
              ))}
            </ul>
          </details>
        )}

        {answer.dashboard_links.length > 0 && (
          <div className="flex gap-3 text-xs">
            {answer.dashboard_links.map((l) => (
              <Link key={l} to={l.startsWith("/app") ? l : `/app${l}`} className="text-accent hover:underline">
                Open in dashboard →
              </Link>
            ))}
          </div>
        )}
      </Card>
    </div>
  );
}
