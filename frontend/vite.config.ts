import { defineConfig, loadEnv } from 'vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const proxy = env.MEDICA_API_PROXY
    ? {
        '/api': {
          target: env.MEDICA_API_PROXY,
          changeOrigin: true,
          rewrite: (path: string) => path.replace(/^\/api/, ''),
        },
      }
    : undefined

  return { server: { proxy }, preview: { proxy } }
})
