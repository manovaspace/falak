import type { SystemVersionLabels } from "@manovaspace/versioning";
import type { MessageKey } from "./i18n";

/**
 * The version widget's labels in the reader's language. The widget ships
 * English defaults, so the shell passes its own copy for every label.
 */
export function systemVersionLabels(
  t: (key: MessageKey) => string,
): Partial<SystemVersionLabels> {
  return {
    version: t("systemVersionLabel"),
    openDetails: t("systemVersionOpenDetails"),
    dialogTitle: t("systemVersionDialogTitle"),
    webFrontend: t("systemVersionWebFrontend"),
    apiBackend: t("systemVersionApiBackend"),
    versionField: t("systemVersionVersionField"),
    buildIdField: t("systemVersionBuildIdField"),
    builtAtField: t("systemVersionBuiltAtField"),
    contractVersionField: t("systemVersionContractField"),
    apiUnavailable: t("systemVersionApiUnavailable"),
    copySystemInfo: t("systemVersionCopy"),
    copied: t("systemVersionCopied"),
    copyFailed: t("systemVersionCopyFailed"),
    close: t("systemVersionClose"),
  };
}
