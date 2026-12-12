import { Modal } from "../ui/modal";
import Button from "../ui/button/Button";

interface ConfirmDialogProps {
  isOpen: boolean;
  title: string;
  description: string;
  confirmLabel?: string;
  submitting?: boolean;
  onConfirm: () => void;
  onClose: () => void;
}

export default function ConfirmDialog({
  isOpen,
  title,
  description,
  confirmLabel = "Confirm",
  submitting = false,
  onConfirm,
  onClose,
}: ConfirmDialogProps) {
  function handleClose() {
    if (!submitting) onClose();
  }

  return (
    <Modal isOpen={isOpen} onClose={handleClose} className="m-4 max-w-[520px]">
      <div className="rounded-3xl bg-white p-6 dark:bg-gray-900 sm:p-8">
        <div className="pr-12">
          <h2 className="text-xl font-semibold text-gray-800 dark:text-white/90">
            {title}
          </h2>
          <p className="mt-3 text-sm leading-6 text-gray-500 dark:text-gray-400">
            {description}
          </p>
        </div>

        <div className="mt-7 flex justify-end gap-3">
          <Button
            size="sm"
            variant="outline"
            onClick={handleClose}
            disabled={submitting}
          >
            Cancel
          </Button>
          <Button
            size="sm"
            variant="danger"
            onClick={onConfirm}
            disabled={submitting}
          >
            {submitting ? "Processing..." : confirmLabel}
          </Button>
        </div>
      </div>
    </Modal>
  );
}
