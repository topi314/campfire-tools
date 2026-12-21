interface FailedRequest {
  data?: unknown;
  statusCode?: number;
}

// errorMessage is the message the backend sent with a failed request, the one of an error from our own code, or a
// generic one.
export function errorMessage(error: unknown): string {
  const failed = error instanceof Error ? (error as FailedRequest & Error) : undefined;
  const message = (failed?.data as { error?: unknown } | undefined)?.error;
  if (typeof message === "string" && message) {
    return message;
  }
  if (failed && failed.name !== "FetchError") {
    return failed.message;
  }
  if (failed?.statusCode) {
    return "The server can't answer right now, please try again later";
  }
  return "The server can't be reached. Check your connection and try again.";
}

// errorStatus is the HTTP status of a failed request, 0 when it never got an answer.
export function errorStatus(error: unknown): number {
  return (error as FailedRequest | undefined)?.statusCode ?? 0;
}

// api calls the website API of the backend (/api/web). It sends the login cookie, which is same-origin anyway.
export const api = $fetch.create({
  baseURL: "/api/web",
  credentials: "same-origin",
});

// download posts to a route that answers with a file (CSV, ZIP) and saves it under the name the server gave.
export async function download(url: string, body: unknown): Promise<void> {
  const res = await fetch(url, {
    method: "POST",
    credentials: "same-origin",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body),
  });
  if (!res.ok) {
    let message = "The download failed";
    try {
      const data = await res.json();
      if (data?.error) message = data.error;
    } catch {
      // not JSON
    }
    throw new Error(message);
  }
  const disposition = res.headers.get("Content-Disposition") ?? "";
  const name = /filename="?([^";]+)"?/.exec(disposition)?.[1] ?? "export";
  const blob = await res.blob();
  const link = document.createElement("a");
  link.href = URL.createObjectURL(blob);
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 10_000);
}

// loginURL is where the login with Discord starts; after it the backend sends people back to `back`.
export function loginURL(back: string): string {
  return `/tracker/login?rd=${encodeURIComponent(back)}`;
}
