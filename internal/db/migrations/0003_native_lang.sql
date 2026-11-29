ALTER TABLE user_settings ADD COLUMN native_lang TEXT NOT NULL DEFAULT '';
UPDATE user_settings SET native_lang = 'ru';
INSERT INTO user_settings (user_name, native_lang, rev)
  SELECT DISTINCT user_name, 'ru', (SELECT value FROM meta WHERE key = 'rev') FROM library_given WHERE true
  ON CONFLICT (user_name) DO NOTHING;

ALTER TABLE categories ADD COLUMN translation_lang TEXT;
UPDATE categories SET translation_lang = 'ru',
  library_key = substr(library_key, 1, instr(library_key, '/')) || 'ru/' || substr(library_key, instr(library_key, '/') + 1)
  WHERE library_key IS NOT NULL;
