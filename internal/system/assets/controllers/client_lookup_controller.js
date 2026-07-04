window.StimulusControllers = window.StimulusControllers || {};

window.StimulusControllers["client-lookup"] = class extends Stimulus.Controller {
  static targets = ["nit", "dv", "businessName", "address", "phone", "email"];

  lookup() {
    const nit = this.nitTarget.value.trim();
    if (!nit || nit.length < 5) return;

    fetch(`/api/clientes/${nit}`)
      .then((res) => {
        if (!res.ok) throw new Error("Not found");
        return res.json();
      })
      .then((data) => {
        if (data.dv && this.hasDvTarget) this.dvTarget.value = data.dv;
        if (data.business_name && this.hasBusinessNameTarget)
          this.businessNameTarget.value = data.business_name;
        if (data.address && this.hasAddressTarget)
          this.addressTarget.value = data.address;
        if (data.phone && this.hasPhoneTarget)
          this.phoneTarget.value = data.phone;
        if (data.email && this.hasEmailTarget)
          this.emailTarget.value = data.email;
      })
      .catch(() => {});
  }
};
