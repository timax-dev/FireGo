import type { Ref } from 'vue';

interface PostSubmitOptions {
  loading: Ref<boolean>;
  validate: () => Promise<unknown>;
  save: () => Promise<unknown>;
  onSuccess: () => void;
  onInvalid: () => void;
}

/** Consume expected HTTP/validation rejections; the HTTP layer already explains them. */
export async function submitPostForm(options: PostSubmitOptions): Promise<void> {
  options.loading.value = true;
  try {
    let result: unknown;
    try {
      result = await options.validate();
    } catch (_) {
      options.onInvalid();
      return;
    }
    // Naive UI resolves { warnings: undefined } when validation succeeds.
    if (Array.isArray(result) && result.length > 0) {
      options.onInvalid();
      return;
    }
    try {
      await options.save();
    } catch (_) {
      // Keep the form open and preserve its values for a readonly/permission rejection.
      return;
    }
    options.onSuccess();
  } finally {
    options.loading.value = false;
  }
}
