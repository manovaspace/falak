import type {
  AssetAcquisition,
  AssetCount,
  AssetCountLine,
  AssetDisposalKind,
  AssetDraft,
  AssetLink,
  AssetOwnership,
  AssetReminder,
  AssetStatus,
} from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n";

export type Tone = "neutral" | "success" | "warning" | "danger" | "default";

const STATUS_LABEL_KEYS: Record<AssetStatus, MessageKey> = {
  in_service: "assetsStatusInService",
  in_repair: "assetsStatusInRepair",
  idle: "assetsStatusIdle",
  disposed: "assetsStatusDisposed",
  lost: "assetsStatusLost",
};

const STATUS_TONES: Record<AssetStatus, Tone> = {
  in_service: "success",
  in_repair: "warning",
  idle: "neutral",
  disposed: "neutral",
  lost: "danger",
};

export function assetStatusLabelKey(status: AssetStatus): MessageKey {
  return STATUS_LABEL_KEYS[status];
}

export function assetStatusTone(status: AssetStatus): Tone {
  return STATUS_TONES[status];
}

const OWNERSHIP_KEYS: Record<AssetOwnership, MessageKey> = {
  owned: "assetsOwnershipOwned",
  leased: "assetsOwnershipLeased",
  landlord: "assetsOwnershipLandlord",
  owner_lent: "assetsOwnershipOwnerLent",
};

export function ownershipLabelKey(ownership: AssetOwnership): MessageKey {
  return OWNERSHIP_KEYS[ownership];
}

const ACQUISITION_KEYS: Record<AssetAcquisition, MessageKey> = {
  purchase: "assetsAcquisitionPurchase",
  opening: "assetsAcquisitionOpening",
  owner_contribution: "assetsAcquisitionOwnerContribution",
  donation: "assetsAcquisitionDonation",
  found: "assetsAcquisitionFound",
};

export function acquisitionLabelKey(acquisition: AssetAcquisition): MessageKey {
  return ACQUISITION_KEYS[acquisition];
}

const DISPOSAL_KEYS: Record<AssetDisposalKind, MessageKey> = {
  sale: "assetsDisposalSale",
  scrap: "assetsDisposalScrap",
  donation: "assetsDisposalDonation",
  return_to_supplier: "assetsDisposalReturnToSupplier",
  write_off: "assetsDisposalWriteOff",
};

export function disposalKindLabelKey(kind: AssetDisposalKind): MessageKey {
  return DISPOSAL_KEYS[kind];
}

const DRAFT_STATUS_KEYS: Record<AssetDraft["status"], MessageKey> = {
  open: "assetsDraftStatusOpen",
  completed: "assetsDraftStatusCompleted",
  dismissed: "assetsDraftStatusDismissed",
  unlinked: "assetsDraftStatusUnlinked",
};

const DRAFT_STATUS_TONES: Record<AssetDraft["status"], Tone> = {
  open: "warning",
  completed: "success",
  dismissed: "neutral",
  unlinked: "danger",
};

export function draftStatusLabelKey(status: AssetDraft["status"]): MessageKey {
  return DRAFT_STATUS_KEYS[status];
}

export function draftStatusTone(status: AssetDraft["status"]): Tone {
  return DRAFT_STATUS_TONES[status];
}

export function linkRelationLabelKey(
  relation: AssetLink["relation"],
): MessageKey {
  switch (relation) {
    case "acquired_from":
      return "assetsLinkAcquiredFrom";
    case "repairs":
      return "assetsLinkRepairs";
    case "improves":
      return "assetsLinkImproves";
  }
}

export function eventKindLabelKey(kind: string): MessageKey {
  switch (kind) {
    case "acquired":
      return "assetsEventAcquired";
    case "edited":
      return "assetsEventEdited";
    case "moved":
      return "assetsEventMoved";
    case "assigned":
      return "assetsEventAssigned";
    case "status_changed":
      return "assetsEventStatusChanged";
    case "disposed":
      return "assetsEventDisposed";
    case "repaired":
      return "assetsEventRepaired";
    case "improved":
      return "assetsEventImproved";
    case "serviced":
      return "assetsEventServiced";
    case "unlinked":
      return "assetsEventUnlinked";
    case "completed":
      return "assetsEventCompleted";
    default:
      return "assetsEventEdited";
  }
}

export function countStatusLabelKey(status: AssetCount["status"]): MessageKey {
  return status === "open"
    ? "assetsCountsStatusOpen"
    : "assetsCountsStatusClosed";
}

export function countStatusTone(status: AssetCount["status"]): Tone {
  return status === "open" ? "warning" : "neutral";
}

const COUNT_RESULT_KEYS: Record<AssetCountLine["result"], MessageKey> = {
  found: "assetsCountsResultFound",
  missing: "assetsCountsResultMissing",
  damaged: "assetsCountsResultDamaged",
  wrong_location: "assetsCountsResultWrongLocation",
  unexpected: "assetsCountsResultUnexpected",
};

const COUNT_RESULT_TONES: Record<AssetCountLine["result"], Tone> = {
  found: "success",
  missing: "danger",
  damaged: "warning",
  wrong_location: "warning",
  unexpected: "default",
};

export function countResultLabelKey(
  result: AssetCountLine["result"],
): MessageKey {
  return COUNT_RESULT_KEYS[result];
}

export function countResultTone(result: AssetCountLine["result"]): Tone {
  return COUNT_RESULT_TONES[result];
}

export function proposedResolutionLabelKey(
  resolution: AssetCountLine["proposed_resolution"],
): MessageKey {
  switch (resolution) {
    case "lost":
      return "assetsCountsProposedLost";
    case "in_repair":
      return "assetsCountsProposedInRepair";
    case "moved":
      return "assetsCountsProposedMoved";
    case "none":
      return "assetsCountsProposedNone";
  }
}

export function reminderKindLabelKey(kind: AssetReminder["kind"]): MessageKey {
  return kind === "warranty"
    ? "assetsReminderWarranty"
    : "assetsReminderService";
}
