// Exercises provider registration and model callbacks.
interface Model {
  id: string;
  name: string;
}

export function RegisterProviders(): void {
  __ts2goHost_registerCommand("models", "List model identifiers");
}

export function ListModels(models: Model[]): void {
  for (let i = 0; i < models.length; i = i + 1) {
    console.log(models[i].id + " -> " + models[i].name);
  }
}

export function PickModel(models: Model[], id: string): string {
  for (let i = 0; i < models.length; i = i + 1) {
    if (models[i].id === id) return models[i].name;
  }
  return "unknown";
}
