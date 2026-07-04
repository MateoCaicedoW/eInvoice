window.StimulusControllers = window.StimulusControllers || {};

window.StimulusControllers["line-items"] = class extends Stimulus.Controller {
  static targets = ["container"];

  connect() {
    this.index = this.countItems();
  }

  countItems() {
    return document.querySelectorAll("[data-line-item]").length;
  }

  add() {
    const template = this.containerTarget.querySelector("[data-line-item]");
    if (!template) return;

    const clone = template.cloneNode(true);
    this.index = this.countItems();

    clone.querySelectorAll("[name]").forEach((el) => {
      el.name = el.name.replace(/\[\d+\]/, `[${this.index}]`);
      el.value = "";
    });

    clone
      .querySelectorAll("[data-item-qty], [data-item-val]")
      .forEach((el) => {
        el.value = "0";
      });

    this.containerTarget.appendChild(clone);
    this.reindex();
    this.dispatch("change");
  }

  remove(event) {
    const row = event.target.closest("[data-line-item]");
    if (row && this.countItems() > 1) {
      row.remove();
      this.reindex();
      this.dispatch("change");
    }
  }

  reindex() {
    const rows = document.querySelectorAll("[data-line-item]");
    rows.forEach((row, i) => {
      row.querySelectorAll("[name]").forEach((el) => {
        el.name = el.name.replace(/\[\d+\]/, `[${i}]`);
      });
    });
  }
};
