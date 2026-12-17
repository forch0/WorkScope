import { useEffect, useRef, useState } from "react";
import { Link } from "react-router-dom";
import { Button, Card } from "@heroui/react";
import { MessageSquarePlus, SendHorizonal, ShieldAlert, Sparkles } from "lucide-react";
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

  const submit = async () => {
    const question = input.trim();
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
      <aside className="w-64 shrink-0 space-y-2 overflow-y-auto">
        <Button className="w-full" onPress={() => { setActiveId(undefined); setPending([]); }}>
          <MessageSquarePlus size={15} /> New conversation
        </Button>
        {convs.isLoading && <LoadingState />}
        {(convs.data?.data ?? []).map((c) => (
          <button
            key={c.id}
            onClick={() => { setActiveId(c.id); setPending([]); }}
            className={`w-full rounded-md px-3 py-2 text-left text-sm transition-colors ${
              c.id === activeId ? "bg-default-200 font-medium" : "hover:bg-default-100"
            }`}
          >
            {c.title || "Untitled"}
          </button>
        ))}
      </aside>

      {/* Chat thread */}
      <section className="flex min-w-0 flex-1 flex-col">
        <header className="pb-3">
          <h1 className="text-2xl font-semibold">AI Analyst</h1>
          <p className="text-sm text-default-500">
            Ask analytical questions — every figure comes from the platform's metric tools.
          </p>
        </header>

        <div className="flex-1 space-y-4 overflow-y-auto rounded-lg border border-default-200 p-4">
          {detail.isLoading && <LoadingState label="Loading conversation" />}
          {detail.error && <ErrorState error={detail.error} />}
          {thread.length === 0 && !detail.isLoading && (
            <div className="flex h-full flex-col items-center justify-center gap-2 text-default-400">
              <Sparkles size={28} />
              <p className="text-sm">Try: “what are the biggest operational bottlenecks?”</p>
            </div>
          )}
          {thread.map((t, i) =>
            t.role === "user" ? (
              <div key={i} className="flex justify-end">
                <div className="max-w-[70%] rounded-2xl bg-primary px-4 py-2 text-sm text-primary-foreground">
                  {t.text}
                </div>
              </div>
            ) : (
              <AssistantTurn key={i} answer={t.answer} />
            ),
          )}
          {ask.isPending && (
            <div className="text-sm text-default-400">Analysing…</div>
          )}
          <div ref={bottomRef} />
        </div>

        <form
          className="mt-3 flex gap-2"
          onSubmit={(e) => { e.preventDefault(); void submit(); }}
        >
          <input
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="Ask about issues, pull requests, requests, departments…"
            className="flex-1 rounded-md border border-default-300 bg-transparent px-3 py-2 text-sm"
          />
          <Button type="submit" isDisabled={!input.trim() || ask.isPending}>
            <SendHorizonal size={15} /> Ask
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
        <Card className="max-w-[80%] border-warning-300 bg-warning-50">
          <Card.Content className="flex items-start gap-2 p-4 text-sm">
            <ShieldAlert size={16} className="mt-0.5 shrink-0 text-warning" />
            <span>{answer.refusal_reason || answer.answer}</span>
          </Card.Content>
        </Card>
      </div>
    );
  }
  return (
    <div className="flex justify-start">
      <Card className="max-w-[85%]">
        <Card.Content className="space-y-3 p-4">
          <p className="text-sm">{answer.answer}</p>

          {answer.figures.length > 0 && (
            <div className="flex flex-wrap gap-2">
              {answer.figures.map((f, i) => (
                <div key={i} className="rounded-md bg-default-100 px-3 py-1.5 text-xs">
                  <span className="text-default-500">{f.label.replace(/_/g, " ")}</span>{" "}
                  <span className="font-semibold">{String(f.value ?? "—")}</span>{" "}
                  {f.unit && <span className="text-default-400">{f.unit}</span>}
                </div>
              ))}
            </div>
          )}

          {answer.interpretation && (
            <p className="border-l-2 border-default-300 pl-3 text-sm italic text-default-500">
              <span className="not-italic font-medium">Possible interpretation: </span>
              {answer.interpretation}
            </p>
          )}

          {answer.evidence.length > 0 && (
            <details className="text-xs text-default-500">
              <summary className="cursor-pointer font-medium">Evidence</summary>
              <ul className="mt-1 space-y-1">
                {answer.evidence.map((e, i) => (
                  <li key={i}>
                    <code>{e.tool}</code> · {e.metric_keys.join(", ") || "—"} ·{" "}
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
                <Link key={l} to={l} className="text-primary hover:underline">
                  Open in dashboard →
                </Link>
              ))}
            </div>
          )}
        </Card.Content>
      </Card>
    </div>
  );
}
