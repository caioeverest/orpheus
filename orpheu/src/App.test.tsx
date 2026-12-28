import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";
import AppView from "./App";
import { App } from "./lib/api";
import SearchPanel from "./components/SearchPanel";
import Sessions from "./components/Sessions";

vi.mock("../bindings/github.com/caioeverest/orpheus/orpheu/app", () => ({
  App: {
    ApplyIcon: vi.fn().mockResolvedValue(undefined),
    AvailableUpdate: vi.fn().mockResolvedValue(""),
    ApplyDisplayMode: vi.fn().mockResolvedValue("single"),
    HostSession: vi.fn().mockResolvedValue(null),
    SetHostSession: vi.fn().mockResolvedValue(undefined),
  },
}));

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  localStorage.clear();
});

it("waits for a click before downloading, prevents double clicks and allows a retry", async () => {
  vi.spyOn(App, "Me").mockResolvedValue(null);
  vi.spyOn(App, "AvailableUpdate").mockResolvedValue("0.2.0");
  const install = vi
    .spyOn(App, "InstallUpdate")
    .mockRejectedValueOnce(new Error("download failed"))
    .mockReturnValue(new Promise<void>(() => {}));
  render(<AppView />);

  expect(await screen.findByText("Orpheu 0.2.0 is available")).toBeVisible();
  expect(install).not.toHaveBeenCalled();
  fireEvent.click(screen.getByRole("button", { name: "Update and restart" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("Update failed");
  fireEvent.click(screen.getByRole("button", { name: "Retry update" }));
  const busy = screen.getByRole("button", {
    name: "Downloading and verifying…",
  });
  expect(busy).toBeDisabled();
  fireEvent.click(busy);
  expect(install).toHaveBeenCalledTimes(2);
});

it("keeps login usable when the update check is unavailable", async () => {
  vi.spyOn(App, "Me").mockResolvedValue(null);
  vi.spyOn(App, "AvailableUpdate").mockRejectedValue(new Error("offline"));
  render(<AppView />);
  expect(await screen.findByRole("button", { name: "Sign in" })).toBeVisible();
  expect(screen.queryByText("Update and restart")).not.toBeInTheDocument();
});

it("shows a required password change before loading a session", async () => {
  vi.spyOn(App, "Me").mockResolvedValue({
    ID: 1,
    Username: "ana",
    Role: "user",
    MustChangePassword: true,
  });
  const adopt = vi.spyOn(App, "AdoptSession");
  render(<AppView />);
  expect(
    await screen.findByRole("button", { name: "Change password" }),
  ).toBeVisible();
  expect(adopt).not.toHaveBeenCalled();
});

it("opens the selected active session and keeps the local host token", async () => {
  const host = { sessionId: 1, hostToken: "local" };
  localStorage.setItem("orpheus.hostSession", JSON.stringify(host));
  const sessions = [1, 2, 3].map((id) => ({
    id,
    active: id !== 3,
    startedAt: "2026-10-01",
    songCount: 2,
  }));
  const request = vi
    .fn()
    .mockResolvedValueOnce(Response.json({ sessions }))
    .mockResolvedValueOnce(Response.json(sessions[1]));
  vi.stubGlobal("fetch", request);
  const onOpen = vi.fn(async (id: number) => {
    await App.OpenSession(id);
  });
  render(
    <Sessions
      currentID={1}
      onOpen={onOpen}
      onClose={vi.fn()}
      onEnd={vi.fn()}
    />,
  );
  fireEvent.click(await screen.findByRole("button", { name: "Open" }));
  expect(onOpen).toHaveBeenCalledWith(2);
  await onOpen.mock.results[0].value;
  expect(request.mock.calls[1][0]).toMatch(/\/sessions\/2$/);
  expect(JSON.parse(localStorage.getItem("orpheus.hostSession")!)).toEqual(
    host,
  );
});

it("adds a song with a free-text lead and up to four companions in selection order", async () => {
  const song = {
    videoId: "v1",
    title: "Song",
    channel: "Band",
    thumbnailUrl: "cover",
    durationSecs: 125,
    isKaraoke: true,
  };
  const guests = ["Ana", "Bob", "Cid", "Dan", "Eva"].map((name, i) => ({
    id: i + 1,
    name,
  }));
  const request = vi
    .fn()
    .mockResolvedValueOnce(Response.json({ results: [song] }))
    .mockResolvedValueOnce(Response.json({ guests }))
    .mockResolvedValueOnce(
      Response.json({ ...song, id: 1, sessionId: 7, status: "queued" }),
    );
  vi.stubGlobal("fetch", request);
  render(
    <SearchPanel
      sessionID={7}
      onAdd={async (input) => {
        await App.AddToQueue(7, input);
      }}
    />,
  );
  fireEvent.change(screen.getByRole("textbox"), { target: { value: "Song" } });
  fireEvent.click(screen.getByRole("button", { name: "Search" }));
  expect(await screen.findByText("Band · 2:05")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: "Add" }));
  const picker = within(screen.getByRole("dialog"));
  for (const name of ["Bob", "Ana", "Cid", "Dan"]) {
    fireEvent.click(await picker.findByRole("button", { name }));
  }
  fireEvent.change(picker.getByRole("textbox"), {
    target: { value: "  Mel  " },
  });
  fireEvent.click(picker.getByRole("button", { name: /Mel/ }));
  expect(picker.getByRole("button", { name: "Eva" })).toBeDisabled();
  fireEvent.click(picker.getByRole("button", { name: "Add" }));
  await screen.findByRole("button", { name: "Add" });
  const [url, init] = request.mock.calls[2];
  expect(url).toMatch(/\/sessions\/7\/queue$/);
  expect(JSON.parse(init.body)).toEqual({
    videoId: "v1",
    title: "Song",
    artist: "Band",
    artworkUrl: "cover",
    singerName: "Mel",
    companionGuestIds: [2, 1, 3, 4],
  });
});
