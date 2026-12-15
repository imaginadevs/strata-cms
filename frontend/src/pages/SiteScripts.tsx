/**
 * Tracking scripts — lets a tenant paste its analytics/marketing snippets
 * (Google Analytics, Tag Manager, Ads, Meta Pixel…) into two independent
 * fields. The website prints `head` at the end of <head> and `body` right after
 * the opening <body> tag on every page, so the client never touches the code.
 *
 * GET /site-scripts is readable by any signed-in user; PUT needs
 * cms_site_scripts:update (Administrator bypasses).
 */
import { useEffect, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";
import { AlertTriangle, CheckCircle2, Code2, Info } from "lucide-react";
import { Card, CardHeader, CardTitle } from "@/components/ui/Card";
import { Button } from "@/components/ui/Button";
import { get, put } from "@/lib/api";
import type { SiteScripts } from "@/types";

const MAX_BYTES = 64 * 1024;

/** Cheap checks for the paste mistakes we actually see. Returns i18n keys. */
function lint(code: string): string[] {
  const src = code.trim();
  if (!src) return [];
  const out: string[] = [];
  if (!src.includes("<")) out.push("siteScripts.warnNoTag");
  const open = (src.match(/<script\b/gi) ?? []).length;
  const close = (src.match(/<\/script>/gi) ?? []).length;
  if (open !== close) out.push("siteScripts.warnUnbalanced");
  if (/<\/?(html|head|body)\b/i.test(src)) out.push("siteScripts.warnDocumentTags");
  if (new Blob([src]).size > MAX_BYTES) out.push("siteScripts.warnTooLarge");
  return out;
}

function SnippetField({
  id,
  title,
  where,
  examples,
  placeholder,
  value,
  onChange,
  readOnly,
}: {
  id: string;
  title: string;
  where: string;
  examples: string;
  placeholder: string;
  value: string;
  onChange: (v: string) => void;
  readOnly: boolean;
}) {
  const { t } = useTranslation();
  const warnings = lint(value);
  return (
    <Card>
      <CardHeader className="mb-2">
        <CardTitle>
          <label htmlFor={id} className="flex items-center gap-2">
            <Code2 size={16} className="text-brand-600 dark:text-brand-300" />
            {title}
          </label>
        </CardTitle>
      </CardHeader>
      <p className="text-sm text-slate-600 dark:text-slate-300">{where}</p>
      <p className="mt-1 mb-3 text-xs text-slate-400">{examples}</p>
      <textarea
        id={id}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        readOnly={readOnly}
        spellCheck={false}
        autoCapitalize="off"
        autoCorrect="off"
        rows={12}
        placeholder={placeholder}
        className="input min-h-[14rem] w-full resize-y font-mono text-xs leading-relaxed"
      />
      {warnings.length > 0 && (
        <ul className="mt-2 space-y-1">
          {warnings.map((k) => (
            <li key={k} className="flex items-start gap-1.5 text-xs text-amber-700 dark:text-amber-300">
              <AlertTriangle size={13} className="mt-0.5 shrink-0" />
              {t(k)}
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}

export default function SiteScriptsPage() {
  const { t, i18n } = useTranslation();
  const qc = useQueryClient();

  const { data, isLoading } = useQuery({
    queryKey: ["site-scripts"],
    queryFn: () => get<SiteScripts>("/site-scripts"),
  });

  const [head, setHead] = useState("");
  const [body, setBody] = useState("");
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    if (data) {
      setHead(data.head ?? "");
      setBody(data.body ?? "");
    }
  }, [data]);

  const save = useMutation({
    mutationFn: () => put<SiteScripts>("/site-scripts", { head, body }),
    onSuccess: (res) => {
      qc.setQueryData(["site-scripts"], res);
      setSaved(true);
      setTimeout(() => setSaved(false), 2500);
    },
  });

  const err = save.error as (Error & { status?: number }) | null;
  const forbidden = err?.status === 403;
  const dirty = (data?.head ?? "") !== head.trim() || (data?.body ?? "") !== body.trim();
  const tooLarge = [head, body].some((v) => new Blob([v.trim()]).size > MAX_BYTES);

  const updatedAt = data?.updated_at
    ? new Date(data.updated_at).toLocaleString(i18n.language)
    : null;

  return (
    <div className="max-w-3xl space-y-5">
      <div>
        <h1 className="text-2xl font-bold text-slate-900 dark:text-slate-100">{t("siteScripts.title")}</h1>
        <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">{t("siteScripts.subtitle")}</p>
      </div>

      <div className="flex items-start gap-3 rounded-xl border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-400/20 dark:bg-amber-400/10 dark:text-amber-200">
        <AlertTriangle size={16} className="mt-0.5 shrink-0" />
        <p>{t("siteScripts.trustWarning")}</p>
      </div>

      {isLoading ? (
        <Card>
          <p className="text-sm text-slate-400">{t("common.loading")}</p>
        </Card>
      ) : (
        <>
          <SnippetField
            id="site-scripts-head"
            title={t("siteScripts.headTitle")}
            where={t("siteScripts.headWhere")}
            examples={t("siteScripts.headExamples")}
            placeholder={"<!-- Google tag (gtag.js) -->\n<script async src=\"https://www.googletagmanager.com/gtag/js?id=G-XXXXXXXXXX\"></script>\n<script>\n  window.dataLayer = window.dataLayer || [];\n  function gtag(){dataLayer.push(arguments);}\n  gtag('js', new Date());\n  gtag('config', 'G-XXXXXXXXXX');\n</script>"}
            value={head}
            onChange={setHead}
            readOnly={save.isPending}
          />
          <SnippetField
            id="site-scripts-body"
            title={t("siteScripts.bodyTitle")}
            where={t("siteScripts.bodyWhere")}
            examples={t("siteScripts.bodyExamples")}
            placeholder={"<!-- Google Tag Manager (noscript) -->\n<noscript><iframe src=\"https://www.googletagmanager.com/ns.html?id=GTM-XXXXXXX\"\nheight=\"0\" width=\"0\" style=\"display:none;visibility:hidden\"></iframe></noscript>"}
            value={body}
            onChange={setBody}
            readOnly={save.isPending}
          />
        </>
      )}

      <div className="flex items-start gap-2 text-xs text-slate-500 dark:text-slate-400">
        <Info size={14} className="mt-0.5 shrink-0" />
        <p>{t("siteScripts.publishNote")}</p>
      </div>

      <div className="flex flex-wrap items-center gap-3">
        <Button
          onClick={() => save.mutate()}
          loading={save.isPending}
          disabled={!dirty || tooLarge || isLoading}
        >
          {t("siteScripts.save")}
        </Button>
        {saved && (
          <span className="flex items-center gap-1.5 text-sm text-emerald-600 dark:text-emerald-300">
            <CheckCircle2 size={14} /> {t("common.saved")}
          </span>
        )}
        {err && (
          <span className="text-sm text-red-500 dark:text-red-400">
            {forbidden ? t("siteScripts.forbidden") : t("siteScripts.saveFailed")}
          </span>
        )}
        {updatedAt && !saved && !err && (
          <span className="text-xs text-slate-400">{t("siteScripts.updatedAt", { date: updatedAt })}</span>
        )}
      </div>
    </div>
  );
}
