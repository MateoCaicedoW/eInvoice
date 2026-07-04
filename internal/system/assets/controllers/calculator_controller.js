window.StimulusControllers = window.StimulusControllers || {};

window.StimulusControllers.calculator = class extends Stimulus.Controller {
  static targets = ["subtotal", "tax", "total"];

  connect() {
    this.recalculate();
  }

  recalculate() {
    const rows = document.querySelectorAll("[data-line-item]");
    let subtotal = 0;

    rows.forEach((row) => {
      const qty = parseFloat(row.querySelector("[data-item-qty]")?.value) || 0;
      const val = parseFloat(row.querySelector("[data-item-val]")?.value) || 0;
      subtotal += qty * val;
    });

    const tax = subtotal * 0.19;
    const total = subtotal + tax;

    if (this.hasSubtotalTarget) this.subtotalTarget.value = subtotal.toFixed(2);
    if (this.hasTaxTarget) this.taxTarget.value = tax.toFixed(2);
    if (this.hasTotalTarget) this.totalTarget.value = total.toFixed(2);
  }
};
