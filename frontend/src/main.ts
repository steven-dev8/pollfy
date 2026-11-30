import { createApp, watchEffect } from "vue";
import { createRouter, createWebHistory } from "vue-router";
import "@fontsource-variable/geist";
import { i18n, tr } from "./lib/i18n";
import App from "./App.vue";
import LandingPage from "./views/LandingPage.vue";
import CreatePoll from "./views/CreatePoll.vue";
import VotePoll from "./views/VotePoll.vue";
import AdminPoll from "./views/AdminPoll.vue";
import NotFound from "./views/NotFound.vue";
import "./style.css";
import "./motion.css";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      alias: "/index.html",
      component: LandingPage,
      meta: { title: "Enquetes para decidir em grupo", landing: true },
    },
    {
      path: "/create",
      component: CreatePoll,
      meta: { title: "Criar enquete" },
    },
    { path: "/p/:id", component: VotePoll, meta: { title: "Votar" } },
    {
      path: "/p/:id/admin",
      component: AdminPoll,
      meta: { title: "Administrar enquete" },
    },
    {
      path: "/:pathMatch(.*)*",
      component: NotFound,
      meta: { title: "Página não encontrada" },
    },
  ],
  scrollBehavior: () => ({ top: 0 }),
});
watchEffect(() => {
  document.title = `Pollfy · ${tr(String(router.currentRoute.value.meta.title || "Criar enquete"))}`;
});
createApp(App).use(i18n).use(router).mount("#app");
