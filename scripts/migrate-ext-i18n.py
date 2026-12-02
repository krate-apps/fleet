#!/usr/bin/env python3
"""Migrate ui/extension.json schema 1 → 2 with ui/i18n/{en,fr}.json packs."""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
EXT_ROOT = ROOT / "extensions"

# Common UI phrase translations (longest match first).
PHRASES: list[tuple[str, str]] = sorted(
    [
        ("Add or update feed", "Ajouter ou mettre à jour un flux"),
        ("Poll feeds now", "Interroger les flux maintenant"),
        ("Show feed status", "Afficher l’état des flux"),
        ("Feed URL", "URL du flux"),
        ("Torrent label", "Étiquette torrent"),
        ("Include title regex (RE2)", "Regex d’inclusion du titre (RE2)"),
        ("Exclude title regex (RE2)", "Regex d’exclusion du titre (RE2)"),
        ("Poll interval seconds (min 60)", "Intervalle d’interrogation en secondes (min. 60)"),
        ("Intake gatewayId (optional)", "gatewayId d’intake (optionnel)"),
        ("loginmgr account name (optional)", "Nom de compte loginmgr (optionnel)"),
        ("How often the worker wakes up.", "Fréquence de réveil du worker."),
        ("Registered client id (local-rtorrent, or a gateway id).", "Identifiant client enregistré (local-rtorrent, ou un id de passerelle)."),
        ("Master switch for this worker.", "Interrupteur principal de ce worker."),
        ("Add a feed URL, then optionally filter titles and pick where torrents land.", "Ajoutez une URL de flux, filtrez éventuellement les titres et choisissez la destination."),
        ("More options", "Plus d’options"),
        ("Leave blank to keep current", "Laisser vide pour conserver"),
        ("Test connection", "Tester la connexion"),
        ("Save settings", "Enregistrer les paramètres"),
        ("Settings saved", "Paramètres enregistrés"),
        ("Enabled", "Activé"),
        ("Disabled", "Désactivé"),
        ("Optional", "Optionnel"),
        ("Required", "Obligatoire"),
        ("Username", "Nom d’utilisateur"),
        ("Password", "Mot de passe"),
        ("Base URL", "URL de base"),
        ("Webhook URL", "URL du webhook"),
        ("Webhook secret", "Secret du webhook"),
        ("API key", "Clé API"),
        ("API token", "Jeton API"),
        ("Channel", "Canal"),
        ("Interval (minutes)", "Intervalle (minutes)"),
        ("Interval seconds", "Intervalle en secondes"),
        ("Refresh", "Actualiser"),
        ("Collect now", "Collecter maintenant"),
        ("Clear stats", "Effacer les stats"),
        ("Export JSON", "Exporter JSON"),
        ("Export CSV", "Exporter CSV"),
        ("Apply", "Appliquer"),
        ("Save", "Enregistrer"),
        ("Cancel", "Annuler"),
        ("Delete", "Supprimer"),
        ("Remove", "Retirer"),
        ("Add", "Ajouter"),
        ("Update", "Mettre à jour"),
        ("Install", "Installer"),
        ("Configure", "Configurer"),
        ("Status", "État"),
        ("Name", "Nom"),
        ("Label", "Étiquette"),
        ("Title", "Titre"),
        ("Description", "Description"),
        ("Path", "Chemin"),
        ("Directory", "Répertoire"),
        ("Host", "Hôte"),
        ("Port", "Port"),
        ("Token", "Jeton"),
        ("Secret", "Secret"),
        ("Email", "E-mail"),
        ("Device", "Appareil"),
        ("Version", "Version"),
        ("Advanced", "Avancé"),
        ("Default", "Défaut"),
        ("Client", "Client"),
        ("Clients", "Clients"),
        ("Torrent", "Torrent"),
        ("Torrents", "Torrents"),
        ("Tracker", "Tracker"),
        ("Trackers", "Trackers"),
        ("Ratio", "Ratio"),
        ("Bandwidth", "Bande passante"),
        ("Throttle", "Limitation"),
        ("Notifications", "Notifications"),
        ("Discord", "Discord"),
        ("Telegram", "Telegram"),
        ("RSS Feeds", "Flux RSS"),
        ("RSS", "RSS"),
        ("Traffic Stats", "Stats de trafic"),
        ("Web search", "Recherche web"),
        ("Auto Download", "Téléchargement auto"),
        ("Label Bridge", "Pont d’étiquettes"),
        ("File Manager", "Gestionnaire de fichiers"),
        ("MediaInfo", "MediaInfo"),
        ("Metrics", "Métriques"),
        ("Scheduler", "Planificateur"),
        ("History", "Historique"),
        ("Blocklist", "Liste de blocage"),
        ("Cross-seed", "Cross-seed"),
        ("Screenshots", "Captures"),
        ("Spectrogram", "Spectrogramme"),
        ("NFO", "NFO"),
        ("Cookies", "Cookies"),
        ("Automation", "Automatisation"),
        ("Event Hooks", "Hooks d’événements"),
        ("Port Watch", "Surveillance de port"),
        ("Public Throttle", "Limitation publique"),
        ("Post-add Check", "Vérification post-ajout"),
        ("Ratio Colors", "Couleurs de ratio"),
        ("Ratio Groups", "Groupes de ratio"),
        ("Ratio Rules", "Règles de ratio"),
        ("Rclone", "Rclone"),
        ("Servarr Bridge", "Pont Servarr"),
        ("NZB to Torrent", "NZB vers torrent"),
        ("DDL to Torrent", "DDL vers torrent"),
        ("Title Search", "Recherche de titre"),
        ("Tracker Login", "Connexion tracker"),
        ("Tracker Replace", "Remplacement tracker"),
        ("Archive Extract", "Extraction d’archives"),
        ("Disk Cleanup", "Nettoyage disque"),
        ("Duplicate Finder", "Détection de doublons"),
        ("Auto Move", "Déplacement auto"),
        ("Client Logos", "Logos clients"),
        ("XMPP", "XMPP"),
    ],
    key=lambda p: -len(p[0]),
)

WORD_RE = re.compile(r"[A-Za-z][A-Za-z0-9_+./-]{1,}")


def translate_fr(text: str) -> str:
    if not text or not text.strip():
        return text
    # Keep URLs / technical tokens intact
    if text.startswith(("http://", "https://", "unix://", "/", "{")) or "|" in text and len(text) < 40:
        return text
    # Exact phrase
    for en, fr in PHRASES:
        if text == en:
            return fr
    out = text
    for en, fr in PHRASES:
        if en in out:
            out = out.replace(en, fr)
    # Light word-level for leftovers that look English UI
    replacements = {
        "optional": "optionnel",
        "required": "obligatoire",
        "enabled": "activé",
        "disabled": "désactivé",
        "seconds": "secondes",
        "minutes": "minutes",
        "hours": "heures",
        "days": "jours",
        "week": "semaine",
        "month": "mois",
        "year": "année",
        "upload": "envoi",
        "download": "téléchargement",
        "password": "mot de passe",
        "username": "nom d’utilisateur",
        "webhook": "webhook",
        "gateway": "passerelle",
        "label": "étiquette",
        "folder": "dossier",
        "path": "chemin",
        "remote": "distant",
        "local": "local",
        "public": "public",
        "private": "privé",
        "interval": "intervalle",
        "threshold": "seuil",
        "profile": "profil",
        "rule": "règle",
        "rules": "règles",
        "filter": "filtre",
        "filters": "filtres",
        "include": "inclure",
        "exclude": "exclure",
        "regex": "regex",
        "announce": "annonce",
        "seed": "seed",
        "peers": "pairs",
        "files": "fichiers",
        "file": "fichier",
        "action": "action",
        "actions": "actions",
        "confirm": "confirmer",
        "warning": "avertissement",
        "error": "erreur",
        "success": "succès",
        "empty": "vide",
        "none": "aucun",
        "all": "tous",
        "when": "quand",
        "then": "alors",
        "match": "correspondance",
        "matches": "correspondances",
        "complete": "terminé",
        "finished": "terminé",
        "paused": "en pause",
        "stopped": "arrêté",
        "running": "en cours",
        "refresh": "actualiser",
        "reload": "recharger",
        "install": "installer",
        "uninstall": "désinstaller",
        "activate": "activer",
        "deactivate": "désactiver",
        "configure": "configurer",
        "settings": "paramètres",
        "connection": "connexion",
        "connected": "connecté",
        "disconnect": "déconnecter",
        "message": "message",
        "messages": "messages",
        "channel": "canal",
        "chat": "discussion",
        "server": "serveur",
        "account": "compte",
        "accounts": "comptes",
        "token": "jeton",
        "secret": "secret",
        "key": "clé",
        "url": "URL",
        "uri": "URI",
        "http": "HTTP",
        "https": "HTTPS",
        "json": "JSON",
        "csv": "CSV",
        "nfo": "NFO",
        "rss": "RSS",
        "atom": "Atom",
        "irc": "IRC",
        "api": "API",
    }

    def repl_word(m: re.Match[str]) -> str:
        w = m.group(0)
        low = w.lower()
        if low in replacements:
            fr = replacements[low]
            if w[0].isupper():
                return fr[:1].upper() + fr[1:]
            return fr
        return w

    # Only apply word replace if still mostly English (heuristic)
    if out == text or any(ch.isalpha() and ord(ch) < 128 for ch in out):
        out2 = WORD_RE.sub(repl_word, out)
        # Prefer phrase-aware out if we already substituted phrases
        if out != text:
            return out
        return out2
    return out


def migrate_file(path: Path) -> bool:
    data = json.loads(path.read_text(encoding="utf-8"))
    if int(data.get("schema", 1)) >= 2 and (path.parent / "i18n" / "en.json").is_file():
        # Still ensure fr parity file exists for official-looking ids
        en_path = path.parent / "i18n" / "en.json"
        fr_path = path.parent / "i18n" / "fr.json"
        if en_path.is_file() and not fr_path.is_file():
            en = json.loads(en_path.read_text(encoding="utf-8"))
            fr = {k: translate_fr(v) for k, v in en.items()}
            fr_path.write_text(json.dumps(fr, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
            print(f"fr-only {path}")
            return True
        print(f"skip {path}")
        return False

    en: dict[str, str] = {}

    def put(key: str, value: str | None) -> str | None:
        if value is None:
            return None
        text = str(value)
        if text.strip() == "":
            return text
        # Already a key-looking string from partial migrate
        if text.startswith(("pages.", "panels.", "actions.", "columns.", "forms.", "vue.")):
            en.setdefault(text, text.split(".")[-1].replace("-", " ").title())
            return text
        en[key] = text
        return key

    data["schema"] = 2

    for page in data.get("pages") or []:
        pid = page.get("id") or "page"
        page["title"] = put(f"pages.{pid}.title", page.get("title"))

    for panel in data.get("panels") or []:
        pid = panel.get("id") or "panel"
        panel["title"] = put(f"panels.{pid}.title", panel.get("title"))

    for action in data.get("actions") or []:
        aid = action.get("id") or "action"
        action["label"] = put(f"actions.{aid}.label", action.get("label"))

    for col in data.get("columns") or []:
        cid = col.get("id") or "col"
        col["label"] = put(f"columns.{cid}.label", col.get("label"))

    for form in data.get("forms") or []:
        fid = form.get("id") or "form"
        form["title"] = put(f"forms.{fid}.title", form.get("title"))
        if form.get("description"):
            form["description"] = put(f"forms.{fid}.description", form.get("description"))
        if form.get("submitLabel"):
            form["submitLabel"] = put(f"forms.{fid}.submitLabel", form.get("submitLabel"))
        for field in form.get("fields") or []:
            name = field.get("name") or "field"
            prefix = f"forms.{fid}.fields.{name}"
            field["label"] = put(f"{prefix}.label", field.get("label"))
            if field.get("help"):
                field["help"] = put(f"{prefix}.help", field.get("help"))
            if field.get("placeholder"):
                field["placeholder"] = put(f"{prefix}.placeholder", field.get("placeholder"))
            for opt in field.get("options") or []:
                val = opt.get("value") if opt.get("value") is not None else "opt"
                opt["label"] = put(f"{prefix}.options.{val}", opt.get("label"))

    i18n_dir = path.parent / "i18n"
    i18n_dir.mkdir(parents=True, exist_ok=True)
    en_sorted = dict(sorted(en.items()))
    fr_sorted = {k: translate_fr(v) for k, v in en_sorted.items()}
    (i18n_dir / "en.json").write_text(json.dumps(en_sorted, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    (i18n_dir / "fr.json").write_text(json.dumps(fr_sorted, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    path.write_text(json.dumps(data, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    print(f"ok {path} ({len(en_sorted)} keys)")
    return True


def main() -> int:
    paths = sorted({p.resolve() for p in EXT_ROOT.glob("*/ui/extension.json")})
    if not paths:
        print("no extension.json found", file=sys.stderr)
        return 1
    n = 0
    for p in paths:
        if migrate_file(p):
            n += 1
    print(f"migrated {n}/{len(paths)}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
