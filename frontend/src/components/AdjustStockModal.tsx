import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { adjustStock, ApiError } from "../api/client";
import type { MovementType, Product } from "../api/types";
import { parseQty } from "../lib/stockValidation";

interface Props {
  product: Product;
  onClose: () => void;
  onSaved: () => void;
}

function describeError(err: unknown): string {
  if (err instanceof ApiError && err.code === "INSUFFICIENT_STOCK") {
    const sku = err.details?.sku ?? "produk ini";
    const available = err.details?.available;
    const requested = err.details?.requested;
    const parts = [`Stok tidak cukup untuk ${sku}.`];
    if (available !== undefined) parts.push(`Tersedia: ${available}.`);
    if (requested !== undefined) parts.push(`Diminta: ${requested}.`);
    return parts.join(" ");
  }
  return err instanceof Error ? err.message : "Terjadi kesalahan";
}

export default function AdjustStockModal({ product, onClose, onSaved }: Props) {
  const [type, setType] = useState<MovementType>("in");
  const [qtyText, setQtyText] = useState("");
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [fieldError, setFieldError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);

  useEffect(() => {
    if (submitting) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [submitting, onClose]);

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    if (submitting) return;

    const parsed = parseQty(qtyText);
    if (!parsed.ok) {
      setFieldError(parsed.error);
      return;
    }

    setFieldError(null);
    setFormError(null);
    setSubmitting(true);

    const trimmedNote = note.trim();
    try {
      await adjustStock(product.id, {
        type,
        qty: parsed.value,
        ...(trimmedNote !== "" ? { note: trimmedNote } : {}),
      });
      onSaved();
    } catch (err) {
      setFormError(describeError(err));
      setSubmitting(false);
    }
  }

  return (
    <div
      className='modal-overlay'
      onMouseDown={(e) => {
        if (e.target === e.currentTarget && !submitting) onClose();
      }}
    >
      <div className='modal' role='dialog' aria-modal='true' aria-labelledby='adjust-title'>
        <h2 id='adjust-title'>Adjust stock</h2>
        <p className='modal-sub'>
          <span className='mono'>{product.sku}</span> · {product.name} · Stok saat ini: <strong>{product.stock}</strong>
        </p>

        <form onSubmit={handleSubmit} noValidate>
          <fieldset className='field' disabled={submitting}>
            <legend>Direction</legend>
            <label className='radio'>
              <input type='radio' name='direction' value='in' checked={type === "in"} onChange={() => setType("in")} /> IN (masuk)
            </label>
            <label className='radio'>
              <input type='radio' name='direction' value='out' checked={type === "out"} onChange={() => setType("out")} /> OUT (keluar)
            </label>
          </fieldset>

          <div className='field'>
            <label htmlFor='adjust-qty'>Quantity</label>
            <input id='adjust-qty' type='text' inputMode='numeric' autoFocus value={qtyText} onChange={(e) => setQtyText(e.target.value)} disabled={submitting} aria-invalid={fieldError !== null} />
            {fieldError !== null && <p className='field-error'>{fieldError}</p>}
          </div>

          <div className='field'>
            <label htmlFor='adjust-note'>Note (opsional)</label>
            <input id='adjust-note' type='text' value={note} onChange={(e) => setNote(e.target.value)} disabled={submitting} />
          </div>

          {formError !== null && (
            <div className='form-error' role='alert'>
              {formError}
            </div>
          )}

          <div className='modal-actions'>
            <button type='button' onClick={onClose} disabled={submitting}>
              Cancel
            </button>
            <button type='submit' className='primary' disabled={submitting}>
              {submitting ? "Saving…" : "Save"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
