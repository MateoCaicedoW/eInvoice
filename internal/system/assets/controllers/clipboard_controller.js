window.StimulusControllers = window.StimulusControllers || {};

window.StimulusControllers.clipboard = class extends Stimulus.Controller {
  static targets = ["source"];

  copy() {
    const text =
      this.sourceTarget instanceof HTMLInputElement
        ? this.sourceTarget.value
        : this.sourceTarget.textContent;

    navigator.clipboard.writeText(text).then(() => {
      const btn = this.element.querySelector("[data-clipboard-btn]");
      if (btn) {
        const original = btn.textContent;
        btn.textContent = "Copiado!";
        setTimeout(() => {
          btn.textContent = original;
        }, 2000);
      }
    });
  }
};
