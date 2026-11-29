import { ApiError, NetworkError } from '../api/client';

export function errorText(error: unknown): string {
  if (error instanceof NetworkError) {
    return 'No connection. Try again when you are online.';
  }
  if (error instanceof ApiError) {
    switch (error.code) {
      case 'name_taken':
        return 'You already have a category with this name.';
      case 'lang_locked':
        return 'The language can change only while the category has no words.';
      case 'lang_mismatch':
        return 'The categories have different languages.';
      case 'not_found':
        return 'It was deleted, maybe on another device.';
      case 'too_large':
        return 'The file is too large.';
      case 'assist_failed':
        return `Couldn't fill in: ${error.message.replace(/\.$/, '')}.`;
      default:
        return error.message;
    }
  }
  return error instanceof Error ? error.message : 'Something went wrong.';
}
