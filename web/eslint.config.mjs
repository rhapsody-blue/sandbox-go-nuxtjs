// @ts-check
import prettier from 'eslint-config-prettier'
import withNuxt from './.nuxt/eslint.config.mjs'

export default withNuxt(
  { ignores: ['app/types/api.d.ts'] },
  // Formatting is Prettier's job; turn off the rules that conflict with it.
  prettier,
)
