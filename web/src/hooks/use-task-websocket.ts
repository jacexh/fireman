import { useRef, useState, useCallback, useEffect } from "react";
import type { WsOutgoing, WsIncoming, ChatItem, ConnectionStatus } from "@/types/ws";

export function useTaskWebSocket(taskId: string) {
  const wsRef = useRef<WebSocket | null>(null);
  const [status, setStatus] = useState<ConnectionStatus>("disconnected");
  const [items, setItems] = useState<ChatItem[]>([]);
  const [streamingText, setStreamingText] = useState("");
  const streamBuf = useRef("");
  const idCounter = useRef(0);

  const handleIncoming = useCallback((msg: WsIncoming) => {
    const now = Date.now();
    switch (msg.type) {
      case "assistant_text": {
        if (msg.streaming) {
          streamBuf.current += msg.content;
          setStreamingText(streamBuf.current);
        } else {
          const content = streamBuf.current + msg.content;
          streamBuf.current = "";
          setStreamingText("");
          setItems((prev) => [
            ...prev,
            { id: `ws-${++idCounter.current}`, kind: "assistant", content, timestamp: now },
          ]);
        }
        break;
      }
      case "tool_use":
        setItems((prev) => [
          ...prev,
          {
            id: `ws-${++idCounter.current}`,
            kind: "tool_use",
            content: "",
            tool: msg.tool,
            input: msg.input,
            toolStatus: msg.status,
            timestamp: now,
          },
        ]);
        break;
      case "tool_result":
        setItems((prev) => [
          ...prev,
          {
            id: `ws-${++idCounter.current}`,
            kind: "tool_result",
            content: "",
            tool: msg.tool,
            output: msg.output,
            toolStatus: msg.status,
            timestamp: now,
          },
        ]);
        break;
      case "permission_request":
        setItems((prev) => [
          ...prev,
          {
            id: `ws-${++idCounter.current}`,
            kind: "permission_request",
            content: "",
            tool: msg.tool,
            command: msg.command,
            requestId: msg.requestId,
            resolved: false,
            timestamp: now,
          },
        ]);
        break;
      case "file_changed":
        setItems((prev) => [
          ...prev,
          {
            id: `ws-${++idCounter.current}`,
            kind: "status",
            content: `File ${msg.action}: ${msg.path}`,
            timestamp: now,
          },
        ]);
        break;
      case "task_status":
        setItems((prev) => [
          ...prev,
          {
            id: `ws-${++idCounter.current}`,
            kind: "status",
            content: msg.message ?? msg.status,
            timestamp: now,
          },
        ]);
        break;
    }
  }, []);

  const connect = useCallback(() => {
    if (!taskId) return;
    if (wsRef.current) return;

    const token = (() => {
      try {
        const stored = localStorage.getItem("auth");
        if (!stored) return null;
        return JSON.parse(stored).state?.token ?? null;
      } catch {
        return null;
      }
    })();

    const protocol = window.location.protocol === "https:" ? "wss:" : "ws:";
    const url = `${protocol}//${window.location.host}/api/v1/tasks/${taskId}/ws${token ? `?token=${encodeURIComponent(token)}` : ""}`;

    streamBuf.current = "";
    setStreamingText("");
    setStatus("connecting");
    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => setStatus("connected");

    ws.onclose = () => {
      wsRef.current = null;
      setStatus((prev) => (prev === "error" ? "error" : "disconnected"));
    };

    ws.onerror = () => {
      setStatus("error");
    };

    ws.onmessage = (event) => {
      let msg: WsIncoming;
      try {
        msg = JSON.parse(event.data as string);
      } catch {
        return;
      }
      handleIncoming(msg);
    };
  }, [taskId, handleIncoming]);

  const disconnect = useCallback(() => {
    if (wsRef.current) {
      wsRef.current.close();
      wsRef.current = null;
      setStatus("disconnected");
    }
  }, []);

  useEffect(() => {
    return () => disconnect();
  }, [disconnect]);

  const send = useCallback((msg: WsOutgoing) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(msg));
    }
  }, []);

  const sendMessage = useCallback(
    (content: string) => {
      const item: ChatItem = {
        id: `ws-${++idCounter.current}`,
        kind: "user",
        content,
        timestamp: Date.now(),
      };
      setItems((prev) => [...prev, item]);
      send({ type: "message", content });
    },
    [send]
  );

  const respondPermission = useCallback(
    (requestId: string, allowed: boolean) => {
      setItems((prev) =>
        prev.map((it) =>
          it.kind === "permission_request" && it.requestId === requestId
            ? { ...it, resolved: allowed }
            : it
        )
      );
      send({ type: "permission_response", requestId, allowed });
    },
    [send]
  );

  const interrupt = useCallback(() => {
    send({ type: "interrupt" });
  }, [send]);

  return {
    status,
    items,
    streamingText,
    connect,
    disconnect,
    sendMessage,
    respondPermission,
    interrupt,
  };
}
