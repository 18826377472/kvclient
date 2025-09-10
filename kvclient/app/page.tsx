"use client";

import { useCallback, useMemo, useState } from "react";

type SetRequest = { key: string; value: string };
type SetResponse = { ok: boolean };
type GetRequest = { key: string };
type GetResponse = { found: boolean; value?: string; error?: string };

export default function HomePage() {
  const [setKey, setSetKey] = useState("");
  const [setVal, setSetVal] = useState("");
  const [getKey, setGetKey] = useState("");
  const [getResult, setGetResult] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const baseUrl = process.env.NEXT_PUBLIC_KV_BASE_URL || "http://localhost:8080";

  const client = useMemo(() => {
    // 手动定义服务客户端。connect-web 可直接传入方法路径。
    return {
      set: async (req: SetRequest): Promise<SetResponse> => {
        const res = await fetch(`${baseUrl}/kv.KVService/Set`, {
          method: "POST",
          headers: { "Content-Type": "application/json", "Connect-Protocol-Version": "1" },
          body: JSON.stringify(req),
        });
        if (!res.ok) throw new Error("Set 请求失败");
        return res.json();
      },
      get: async (req: GetRequest): Promise<GetResponse> => {
        const res = await fetch(`${baseUrl}/kv.KVService/Get`, {
          method: "POST",
          headers: { "Content-Type": "application/json", "Connect-Protocol-Version": "1" },
          body: JSON.stringify(req),
        });
        if (!res.ok) throw new Error("Get 请求失败");
        return res.json();
      },
    };
  }, [baseUrl]);

  const onSet = useCallback(async () => {
    setLoading(true);
    try {
      const res = await client.set({ key: setKey, value: setVal });
      alert(res.ok ? "设置成功" : "设置失败");
      if (res.ok) {
        setGetKey(setKey);
      }
    } catch (e: any) {
      alert(e.message || "设置失败");
    } finally {
      setLoading(false);
    }
  }, [client, setKey, setVal]);

  const onGet = useCallback(async () => {
    setLoading(true);
    try {
      const res = await client.get({ key: getKey });
      setGetResult(res.found ? res.value || "" : `未找到: ${getKey}`);
    } catch (e: any) {
      setGetResult(e.message || "查询失败");
    } finally {
      setLoading(false);
    }
  }, [client, getKey]);

  return (
    <main style={{ maxWidth: 720, margin: "40px auto", fontFamily: "sans-serif" }}>
      <h1>内存KV存储演示</h1>
      <section style={{ padding: 16, border: "1px solid #ddd", borderRadius: 8, marginBottom: 24 }}>
        <h2>Set 操作</h2>
        <div style={{ display: "flex", gap: 8, marginTop: 8 }}>
          <input
            placeholder="键 key"
            value={setKey}
            onChange={(e) => setSetKey(e.target.value)}
            style={{ flex: 1, padding: 8 }}
          />
          <input
            placeholder="值 value"
            value={setVal}
            onChange={(e) => setSetVal(e.target.value)}
            style={{ flex: 1, padding: 8 }}
          />
          <button onClick={onSet} disabled={loading || !setKey} style={{ padding: "8px 16px" }}>
            {loading ? "处理中..." : "Set"}
          </button>
        </div>
      </section>

      <section style={{ padding: 16, border: "1px solid #ddd", borderRadius: 8 }}>
        <h2>Get 操作</h2>
        <div style={{ display: "flex", gap: 8, marginTop: 8 }}>
          <input
            placeholder="键 key"
            value={getKey}
            onChange={(e) => setGetKey(e.target.value)}
            style={{ flex: 1, padding: 8 }}
          />
          <button onClick={onGet} disabled={loading || !getKey} style={{ padding: "8px 16px" }}>
            {loading ? "处理中..." : "Get"}
          </button>
        </div>
        <div style={{ marginTop: 12, minHeight: 24 }}>
          <strong>结果：</strong> {getResult}
        </div>
      </section>
    </main>
  );
}


