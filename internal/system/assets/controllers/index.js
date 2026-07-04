const application = Stimulus.Application.start();

for (const [name, controller] of Object.entries(window.StimulusControllers || {})) {
  application.register(name, controller);
}
