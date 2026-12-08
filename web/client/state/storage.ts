export type KeyValueStore = {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
};

export type SafeStorage = {
  read(key: string): string | null;
  write(key: string, value: string): boolean;
  persistent(): boolean;
};

export function safeStorage(backing: () => KeyValueStore): SafeStorage {
  const memory = new Map<string, string>();
  let working = true;
  const store = (): KeyValueStore | undefined => {
    try {
      return backing();
    } catch {
      working = false;
      return undefined;
    }
  };
  return {
    read(key) {
      if (working) {
        try {
          const value = store()?.getItem(key);
          if (value !== undefined) {
            return value;
          }
        } catch {
          working = false;
        }
      }
      return memory.get(key) ?? null;
    },
    write(key, value) {
      memory.set(key, value);
      if (!working) {
        return false;
      }
      try {
        const target = store();
        if (target === undefined) {
          return false;
        }
        target.setItem(key, value);
        return true;
      } catch {
        working = false;
        return false;
      }
    },
    persistent: () => working,
  };
}

export const browserStorage = safeStorage(() => window.localStorage);

export function noticeOnce(storage: SafeStorage, onUnsaved: () => void): (key: string, value: string) => void {
  let warned = false;
  return (key, value) => {
    if (!storage.write(key, value) && !warned) {
      warned = true;
      onUnsaved();
    }
  };
}
