import TransactionsRoute from "@falak/web/app/(ops)/finance/transactions/page";
import OpsLayout from "@falak/web/app/(ops)/layout";
import type { Meta, StoryObj } from "@storybook/react-vite";
import { expect, userEvent, waitFor, within } from "storybook/test";
import { ALL_MODULES, ALL_PERMISSIONS } from "../../mocks/fixtures";
import {
  CONTRACT_NAME,
  mockContractFile,
  mockReceiptFile,
  RECEIPT_NAME,
} from "../../mocks/wizard-draft-mock";

const meta: Meta = {
  title: "Flows/Finance/TransactionCreate",
  parameters: {
    layout: "fullscreen",
    falakStandaloneLayout: true,
    falakRouter: {
      pathname: "/finance/transactions",
      search: "action=transaction",
    },
  },
};

export default meta;

export const CreateTransaction: StoryObj = {
  render: () => (
    <OpsLayout>
      <TransactionsRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = within(document.body);
    const skipPhotoBtn = await body.findByRole("button", {
      name: /ادامه بدون تصویر|Continue without image/i,
    });
    await userEvent.click(skipPhotoBtn);

    const continueTypeBtn = await body.findByRole("button", {
      name: /^(ادامه|Continue)$/i,
    });
    await userEvent.click(continueTypeBtn);

    const categoryTrigger = await waitFor(() => {
      const el = document.getElementById("wizard-transaction-category");
      expect(el).not.toBeNull();
      return el!;
    });
    await userEvent.click(categoryTrigger);
    const pickerEl = await waitFor(
      () => {
        const dialogs = document.querySelectorAll('[role="dialog"]');
        const top = dialogs[dialogs.length - 1] as HTMLElement | undefined;
        expect(top).toBeDefined();
        expect(top).not.toBe(categoryTrigger.closest('[role="dialog"]'));
        return top!;
      },
      { timeout: 3000 },
    );
    const pickerDialog = within(pickerEl);
    const categoryChoice = await pickerDialog.findByRole("button", {
      name: /مواد اولیه|Ingredients/i,
    });
    await userEvent.click(categoryChoice);

    await waitFor(
      () => {
        expect(pickerEl.isConnected).toBe(false);
        const el = body.getByLabelText(/عنوان خرید|Transaction Title/i);
        expect(getComputedStyle(el).pointerEvents).not.toBe("none");
      },
      { timeout: 4000 },
    );

    const titleInput = body.getByLabelText(/عنوان خرید|Transaction Title/i);
    await userEvent.type(titleInput, "خرید مرغ تازه");

    const amountInput = await waitFor(
      () => {
        const el = document.getElementById(
          "wizard-transaction-amount",
        ) as HTMLInputElement | null;
        expect(el).not.toBeNull();
        expect(getComputedStyle(el!).pointerEvents).not.toBe("none");
        return el!;
      },
      { timeout: 3000 },
    );
    await userEvent.click(amountInput);
    await userEvent.type(amountInput, "500000");

    const submitBtn = await body.findByRole("button", {
      name: /^(ثبت|Record)$/i,
    });
    await waitFor(() => expect(submitBtn).toBeEnabled());
    await userEvent.click(submitBtn);

    await waitFor(() =>
      expect(body.getByText(/انجام شد|Done/i)).toBeInTheDocument(),
    );
  },
};

async function openStep2AndAddLine() {
  const body = within(document.body);
  const skipPhotoBtn = await body.findByRole("button", {
    name: /ادامه بدون تصویر|Continue without image/i,
  });
  await userEvent.click(skipPhotoBtn);

  const continueTypeBtn = await body.findByRole("button", {
    name: /^(ادامه|Continue)$/i,
  });
  await userEvent.click(continueTypeBtn);

  const addLineBtn = await body.findByRole("button", {
    name: /افزودن قلم|Add line/i,
  });
  await userEvent.click(addLineBtn);
  return body;
}

export const TypeSelectionStep: StoryObj = {
  render: () => (
    <OpsLayout>
      <TransactionsRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = within(document.body);
    const skipPhotoBtn = await body.findByRole("button", {
      name: /ادامه بدون تصویر|Continue without image/i,
    });
    await userEvent.click(skipPhotoBtn);

    await waitFor(() => {
      expect(
        body.getByRole("radio", { name: /هزینه \/ خرید|Transaction \/ Out/i }),
      ).toBeInTheDocument();
      expect(
        body.getByRole("radio", { name: /جابه‌جایی|Transfer/i }),
      ).toBeInTheDocument();
    });
  },
};

export const ItemLinesWithCatalog: StoryObj = {
  render: () => (
    <OpsLayout>
      <TransactionsRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = await openStep2AndAddLine();
    await waitFor(() => {
      expect(body.getByText(/کالای انبار|Inventory item/i)).toBeInTheDocument();
      expect(
        body.getByText(/بدون کالای انبار|No inventory item/i),
      ).toBeInTheDocument();
    });
  },
};

export const ItemLinesWithoutCatalogRead: StoryObj = {
  parameters: {
    falakMock: {
      permissions: ALL_PERMISSIONS.filter(
        (p) => p !== "inventory.catalog.read",
      ),
    },
  },
  render: () => (
    <OpsLayout>
      <TransactionsRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = await openStep2AndAddLine();
    await waitFor(() => {
      expect(
        body.getByLabelText(/شرح قلم|Line description/i),
      ).toBeInTheDocument();
      expect(
        body.queryByText(/کالای انبار|Inventory item/i),
      ).not.toBeInTheDocument();
    });
  },
};

const renderWizard = () => (
  <OpsLayout>
    <TransactionsRoute />
  </OpsLayout>
);

async function uploadMixedAttachments() {
  const input = await waitFor(() => {
    const fileInput = [
      ...document.querySelectorAll<HTMLInputElement>('input[type="file"]'),
    ].find(
      (element) => element.multiple && element.closest("[hidden]") === null,
    );
    expect(fileInput).toBeDefined();
    return fileInput!;
  });
  await userEvent.upload(input, [mockReceiptFile(), mockContractFile()]);
  const body = within(document.body);
  await body.findAllByText(CONTRACT_NAME);
  await waitFor(() =>
    expect(
      body.getByRole("button", { name: /^(ادامه|Continue)$/i }),
    ).toBeEnabled(),
  );
  return body;
}

async function advanceToDetails() {
  const body = within(document.body);
  await userEvent.click(
    await body.findByRole("button", {
      name: /ادامه بدون تصویر|Continue without image/i,
    }),
  );
  await userEvent.click(
    await body.findByRole("button", { name: /^(ادامه|Continue)$/i }),
  );
  return body;
}

export const MixedImageAndPdf: StoryObj = {
  render: renderWizard,
  play: async () => {
    const body = await uploadMixedAttachments();
    expect(body.getAllByText(RECEIPT_NAME).length).toBeGreaterThan(0);
    expect(
      body.getByRole("button", { name: /باز کردن سند|Open document/i }),
    ).toBeInTheDocument();
  },
};

export const RequiredAttachmentWarning: StoryObj = {
  parameters: { falakMock: { wizardDraft: { requiredAttachment: true } } },
  render: renderWizard,
  play: async () => {
    const body = await advanceToDetails();
    expect(
      await body.findByText(/برای این دسته‌بندی پیوست|At least one attachment/i),
    ).toBeInTheDocument();
    expect(
      body.getByRole("button", { name: /^(ثبت|Record)$/i }),
    ).toBeDisabled();
  },
};

export const TransferOnlyAttachments: StoryObj = {
  parameters: {
    falakMock: {
      permissions: ALL_PERMISSIONS.filter(
        (permission) =>
          !permission.startsWith("finance.entries.") &&
          !permission.startsWith("finance.payments."),
      ),
      roles: ["transfer-recorder"],
    },
  },
  render: renderWizard,
  play: async () => {
    const body = await uploadMixedAttachments();
    await userEvent.click(
      body.getByRole("button", { name: /^(ادامه|Continue)$/i }),
    );
    expect(
      body.getByRole("radio", { name: /جابه‌جایی|Transfer/i }),
    ).toBeEnabled();
    expect(
      body.getByRole("radio", { name: /هزینه \/ خرید|Transaction \/ Out/i }),
    ).toBeDisabled();
  },
};

export const RestoredDefaultsAndOverrides: StoryObj = {
  parameters: { falakMock: { wizardDraft: { restore: true } } },
  render: renderWizard,
  play: async () => {
    const body = within(document.body);
    await body.findAllByText(CONTRACT_NAME);
    expect(body.getByDisplayValue("مدارک تحویل کالا")).toBeInTheDocument();
    expect(
      body.getByRole("button", { name: /باز کردن سند|Open document/i }),
    ).toBeInTheDocument();
    const captions = [
      ...document.querySelectorAll<HTMLInputElement>(
        'input[id^="att-caption-"]',
      ),
    ];
    expect(captions.map((input) => input.value)).toEqual([
      "مدارک تحویل کالا",
      "",
    ]);
  },
};

export const UploadFailureAndRetry: StoryObj = {
  parameters: { falakMock: { wizardDraft: { failUpload: 1 } } },
  render: renderWizard,
  play: async () => {
    const body = await uploadMixedAttachments();
    const retry = await body.findByRole("button", {
      name: /تلاش دوباره برای بارگذاری|Retry upload/i,
    });
    await userEvent.click(retry);
    await waitFor(() =>
      expect(
        body.queryByRole("button", {
          name: /تلاش دوباره برای بارگذاری|Retry upload/i,
        }),
      ).not.toBeInTheDocument(),
    );
  },
};

export const SaveFailureAndRetry: StoryObj = {
  parameters: { falakMock: { wizardDraft: { failSave: 1 } } },
  render: renderWizard,
  play: async () => {
    const body = within(document.body);
    const caption = await body.findByLabelText(/توضیح پیوست|Caption/i);
    await userEvent.type(caption, "مدارک تحویل کالا");
    const retry = await body.findByRole("button", {
      name: /تلاش دوباره|Retry/i,
    });
    await userEvent.click(retry);
    await waitFor(() =>
      expect(
        body.queryByRole("button", { name: /تلاش دوباره|Retry/i }),
      ).not.toBeInTheDocument(),
    );
  },
};

export const LongAttachmentNames: StoryObj = {
  parameters: { falakMock: { wizardDraft: { restore: true } } },
  render: renderWizard,
  play: async () => {
    const body = within(document.body);
    await body.findAllByText(CONTRACT_NAME);
    expect(body.getAllByText(RECEIPT_NAME).length).toBeGreaterThan(0);
  },
};

export const ItemLinesInventoryDisabled: StoryObj = {
  parameters: {
    falakMock: {
      modules: ALL_MODULES.filter((m) => m !== "inventory"),
    },
  },
  render: () => (
    <OpsLayout>
      <TransactionsRoute />
    </OpsLayout>
  ),
  play: async () => {
    const body = await openStep2AndAddLine();
    await waitFor(() => {
      expect(
        body.getByLabelText(/شرح قلم|Line description/i),
      ).toBeInTheDocument();
      expect(
        body.queryByText(/کالای انبار|Inventory item/i),
      ).not.toBeInTheDocument();
    });
  },
};
