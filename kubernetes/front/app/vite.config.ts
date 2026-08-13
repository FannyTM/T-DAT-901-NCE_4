import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
})


// import { defineConfig } from 'vite'
// import react from '@vitejs/plugin-react'

// // https://vitejs.dev/config/
// export default defineConfig({
//   plugins: [react()],
//   server: {
//     proxy: {
//       // Proxy pour les requêtes HTTP REST
//       '/api': {
//         target: 'http://backend.default.svc.cluster.local:8000',
//         changeOrigin: true,
//         rewrite: (path: string) => path.replace(/^\/api/, ''), // Retire "/api"
//       },
//       // Proxy pour les WebSockets
//       '/ws': {
//         target: 'ws://backend.default.svc.cluster.local:8000',
//         ws: true, // Active la prise en charge des WebSocket
//         changeOrigin: true, // Change l'origine si nécessaire
//         // Pas besoin de `rewrite` ici pour les WebSocket
//       },
//     },
//     // port: 5173, // Port pour le serveur local
//   },
// });
