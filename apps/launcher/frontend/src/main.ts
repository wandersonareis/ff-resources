import { Events } from "@wailsio/runtime";
import { LauncherService } from "../bindings/ffresources/apps/launcher";
import type { AppEntry } from "../bindings/ffresources/internal/shared/launcher/models";

// Usado quando o manifesto não está disponível (ex.: `bun run dev` sem o
// backend do Wails). Em produção o manifesto é a fonte da verdade.
const FALLBACK_APPS: AppEntry[] = [
    {
        id: "ffx",
        instance_id: "com.ffresources.ffx",
        title: "FFX Series",
        subtitle: "FINAL FANTASY X · X-2 HD Remaster",
        exe: "ffx/spira.exe",
        cover: "covers/ffx-series.avif",
        profiles: [
            { id: "ffx", display: "FFX" },
            { id: "ffx2", display: "FFX-2" },
            { id: "eternalcalm", display: "Eternal Calm" },
            { id: "lastmiss", display: "Last Mission" },
        ],
    },
    {
        id: "ff13",
        instance_id: "com.ffresources.ff13",
        title: "FFXIII Series",
        subtitle: "FINAL FANTASY XIII Trilogy",
        exe: "ff13/pulse.exe",
        cover: "covers/ff13-series.avif",
        profiles: [
            { id: "part1", display: "FINAL FANTASY XIII" },
            { id: "part2", display: "FINAL FANTASY XIII-2" },
            { id: "part3", display: "LRFFXIII" },
        ],
    },
];

const PROFILE_SHORT: Record<string, string> = {
    "FINAL FANTASY XIII": "XIII",
    "FINAL FANTASY XIII-2": "XIII-2",
    LRFFXIII: "LR",
};

const SERIES_TAG: Record<string, string> = {
    ffx: "FFX",
    ff13: "XIII",
};

const RUNNING_EVENT = "launcher:running";

const ARROW_SVG =
    '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" ' +
    'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
    '<line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/></svg>';

const grid = document.getElementById("series-grid")! as HTMLElement;
const notice = document.getElementById("notice")! as HTMLDivElement;
const toast = document.getElementById("toast")! as HTMLDivElement;
const toastMessage = document.getElementById("toast-msg")! as HTMLSpanElement;

let toastTimer: ReturnType<typeof setTimeout> | undefined;

let currentApps: AppEntry[] = FALLBACK_APPS;
let currentEnabled = false;
let installedState = new Map<string, boolean>();
let runningState = new Set<string>();

function showToast(message: string) {
    toastMessage.textContent = message;
    toast.classList.add("is-visible");
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => toast.classList.remove("is-visible"), 5000);
}

function errorMessage(error: unknown): string {
    if (error instanceof Error && error.message) {
        return error.message.replace(/^Error:\s*/i, "");
    }
    if (typeof error === "string") {
        return error.replace(/^Error:\s*/i, "");
    }
    return "Não foi possível abrir o app.";
}

function coverUrl(cover: string | undefined): string {
    if (!cover) {
        return "";
    }
    if (/^[a-z][a-z0-9+.-]*:/i.test(cover) || cover.startsWith("//")) {
        return cover;
    }
    return `/${cover.replace(/^\/+/, "")}`;
}

function createCard(
    app: AppEntry,
    enabled: boolean,
    installed: boolean,
    running: boolean,
): HTMLButtonElement {
    const label = app.title || app.id;
    const card = document.createElement("button");
    card.type = "button";
    card.className = "series-card";
    card.dataset.app = app.id;
    card.dataset.series = app.id === "ff13" ? "ff13" : "ffx";
    card.classList.toggle("is-running", running);
    card.setAttribute(
        "aria-label",
        running ? `${label} em execução` : enabled && installed ? `Abrir ${label}` : `${label} indisponível`,
    );

    const media = document.createElement("span");
    media.className = "card-media";

    const image = document.createElement("img");
    image.className = "card-image";
    image.src = coverUrl(app.cover);
    image.alt = "";
    image.decoding = "async";
    image.loading = "eager";

    const scrim = document.createElement("span");
    scrim.className = "card-scrim";

    const tag = document.createElement("span");
    tag.className = "card-tag";
    tag.textContent = SERIES_TAG[app.id] ?? app.id.toUpperCase();

    media.append(image, scrim, tag);

    if (running) {
        const state = document.createElement("span");
        state.className = "card-state is-running";
        state.textContent = "Em execução";
        media.append(state);
    } else if (enabled && !installed) {
        const state = document.createElement("span");
        state.className = "card-state";
        state.textContent = "Não instalado";
        media.append(state);
    }

    const body = document.createElement("span");
    body.className = "card-body";

    const topline = document.createElement("span");
    topline.className = "card-topline";

    const title = document.createElement("span");
    title.className = "card-title";
    title.textContent = label;

    const arrow = document.createElement("span");
    arrow.className = "card-arrow";
    arrow.innerHTML = ARROW_SVG;

    topline.append(title, arrow);
    body.append(topline);

    if (app.subtitle) {
        const subtitle = document.createElement("span");
        subtitle.className = "card-subtitle";
        subtitle.textContent = app.subtitle;
        body.append(subtitle);
    }

    const profiles = app.profiles ?? [];
    if (profiles.length > 0) {
        const chips = document.createElement("span");
        chips.className = "card-chips";
        for (const profile of profiles) {
            const chip = document.createElement("span");
            chip.className = "chip";
            chip.textContent = PROFILE_SHORT[profile.display] ?? profile.display;
            chips.append(chip);
        }
        body.append(chips);
    }

    const cta = document.createElement("span");
    cta.className = "card-cta";
    if (running) {
        cta.textContent = "Em execução";
    } else if (!enabled) {
        cta.textContent = "Abertura desativada";
    } else if (!installed) {
        cta.textContent = "Instale o app para abrir";
    } else {
        cta.textContent = "Abrir editor";
    }
    body.append(cta);

    card.append(media, body);

    if (running || !enabled || !installed) {
        card.disabled = true;
        card.title = running
            ? `${label} já está em execução.`
            : !enabled
              ? "Disponível apenas no build de produção (task build:launcher)."
              : `${label} não está instalado ao lado do launcher.`;
    }

    return card;
}

function render() {
    const cards = currentApps.map((app) =>
        createCard(
            app,
            currentEnabled,
            installedState.get(app.id) ?? !currentEnabled,
            runningState.has(app.id),
        ),
    );
    grid.replaceChildren(...cards);
}

function updateChrome(mode: string) {
    if (mode === "production") {
        notice.hidden = true;
        return;
    }

    notice.hidden = false;
    notice.textContent =
        mode === "server"
            ? "Modo server: a abertura dos apps fica desativada para evitar conflito de porta do Wails. Use o build de produção."
            : 'Modo dev: a abertura dos apps fica desativada para evitar conflito de porta do Wails. Use "task build:launcher" para gerar o launcher de produção.';
}

function setupRunningEvents() {
    try {
        Events.On(RUNNING_EVENT, (event) => {
            const data = event.data as string[] | null | undefined;
            runningState = new Set(Array.isArray(data) ? data : []);
            render();
        });
    } catch {
        // Sem runtime do Wails (Vite puro): não há evento para escutar.
    }
}

async function boot() {
    let mode = "dev";
    try {
        mode = await LauncherService.Mode();
    } catch {
        // Sem backend (Vite puro): mantém o modo dev e os cards desativados.
    }

    let apps = FALLBACK_APPS;
    try {
        const manifest = await LauncherService.Load("manifest.json");
        if (manifest?.apps?.length) {
            apps = manifest.apps;
        }
    } catch {
        // Mantém o fallback para a tela continuar navegável.
    }

    const enabled = mode === "production";
    const installed = new Map<string, boolean>();
    if (enabled) {
        await Promise.all(
            apps.map(async (app) => {
                try {
                    installed.set(app.id, await LauncherService.Installed(app.id));
                } catch {
                    installed.set(app.id, false);
                }
            }),
        );
    }

    let running: string[] = [];
    try {
        running = (await LauncherService.Running()) ?? [];
    } catch {
        // Backend ausente: começa sem apps rodando.
    }

    currentApps = apps;
    currentEnabled = enabled;
    installedState = installed;
    runningState = new Set(running);

    updateChrome(mode);
    render();
    setupRunningEvents();
}

grid.addEventListener("click", async (event) => {
    const target = event.target as HTMLElement | null;
    const card = target?.closest<HTMLButtonElement>(".series-card");
    if (!card || card.disabled) {
        return;
    }

    const appID = card.dataset.app;
    if (!appID) {
        return;
    }

    const cta = card.querySelector<HTMLSpanElement>(".card-cta");
    const previousLabel = cta?.textContent ?? "";
    card.classList.add("is-busy");
    if (cta) {
        cta.textContent = "Abrindo…";
    }

    try {
        await LauncherService.Launch(appID);
        runningState.add(appID);
        render();
    } catch (error) {
        showToast(errorMessage(error));
        card.classList.remove("is-busy");
        if (cta) {
            cta.textContent = previousLabel;
        }
    }
});

void boot();
