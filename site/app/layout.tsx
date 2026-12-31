import type { Metadata } from "next";
import { Fraunces, Geist_Mono } from "next/font/google";
import "./globals.css";

// The italic is loaded too: a slanted upright isn't the same letters.
const fraunces = Fraunces({
  variable: "--font-fraunces",
  subsets: ["latin"],
  style: ["normal", "italic"],
  axes: ["opsz", "SOFT"],
  display: "swap",
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
  display: "swap",
});

const title = "logmind keeps the reasons behind a project’s changes";
const description =
  "logmind is a small command-line tool. When you choose one way over another, you write down why, in a file in your git repository. A person or an AI agent can read it before they change anything.";

export const metadata: Metadata = {
  title,
  description,
  metadataBase: new URL("https://logmind.dev"),
  alternates: { canonical: "/" },
  openGraph: {
    title,
    description,
    url: "/",
    siteName: "logmind",
    type: "website",
    locale: "en_US",
  },
  twitter: {
    card: "summary_large_image",
    title,
    description,
    creator: "@thrillmot",
  },
  authors: [{ name: "thrillmot", url: "https://github.com/thrillmot" }],
};

export const viewport = { themeColor: "#0e0c0a", colorScheme: "dark" as const };

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${fraunces.variable} ${geistMono.variable} antialiased`}
    >
      <body>{children}</body>
    </html>
  );
}
