import ConfirmModal from "~/components/ConfirmModal.vue";

export interface ConfirmOptions {
  title: string;
  description?: string;
  confirmLabel?: string;
  // danger colors the button red, for things that delete or can't be undone.
  danger?: boolean;
}

// useConfirm asks before doing something that can't easily be undone. It resolves to true when confirmed.
export function useConfirm() {
  const overlay = useOverlay();
  const modal = overlay.create(ConfirmModal);

  return async function confirm(options: ConfirmOptions): Promise<boolean> {
    const result = await modal.open(options).result;
    return result === true;
  };
}
