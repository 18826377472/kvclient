export const metadata = {
  title: "KV Client",
  description: "ConnectRPC KV demo",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="zh-CN">
      <body>{children}</body>
    </html>
  );
}


