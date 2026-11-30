<script setup lang="ts">
import {
  ArrowUp,
  ArrowUpRight,
  ArrowRight,
  Check,
  CalendarDays,
  Link,
  Dumbbell,
  Server,
} from "@lucide/vue";
import { ref } from "vue";
import { useLandingReveal } from "../lib/landingReveal";
import { tr, percentLabel } from "../lib/i18n";
import "../landing.css";
useLandingReveal();
const github = "https://github.com/steven-dev8";
const linkedin = "https://www.linkedin.com/in/carlos-costa-952763328";
const photoFailed = ref(false);
const sampleOptions = ["Cinema", "Jantar", "Um café"];
function top() {
  window.scrollTo({
    top: 0,
    behavior: matchMedia("(prefers-reduced-motion: reduce)").matches
      ? "instant"
      : "smooth",
  });
  document
    .querySelector<HTMLAnchorElement>(".brand")
    ?.focus({ preventScroll: true });
}
</script>
<template>
  <section class="landing-hero" aria-labelledby="landing-title" data-enter>
    <div class="hero-grid wrap">
      <div class="hero-copy">
        <p class="landing-eyebrow">
          Pollfy <span aria-hidden="true">/</span> {{ tr("Enquetes por link") }}
        </p>
        <h1 id="landing-title">
          <span>{{ tr("Uma pergunta.") }}</span><span>{{
            tr("Uma decisão em grupo.")
          }}</span>
        </h1>
        <p class="hero-description">
          {{ tr("Crie uma enquete, compartilhe o link e acompanhe os votos.") }}
        </p>
        <RouterLink to="/create" class="button primary landing-cta"
          >{{ tr("Criar Enquete") }}<ArrowUpRight :size="20" aria-hidden="true"
        /></RouterLink>
        <a href="#about" class="hero-about"
          >{{ tr("Conheça o criador")
          }}<ArrowRight :size="16" aria-hidden="true"
        /></a>
      </div>
      <div class="demo-tile demo-vote" data-reveal data-visual>
        <div class="demo-meta">
          <span>01 / {{ tr("Opiniões") }}</span
          ><span>{{ tr("Exemplo") }}</span>
        </div>
        <p class="demo-question">{{ tr("Qual vai ser o plano?") }}</p>
        <ul class="demo-options">
          <li
            v-for="(option, i) in sampleOptions"
            :key="option"
            data-reveal
            :style="{ '--reveal-delay': `${i * 80}ms` }"
            :class="{ chosen: i === 1 }"
          >
            <span>{{ tr(option) }}</span><span
              class="demo-radio"
              aria-hidden="true"
              ><Check v-if="i === 1" :size="13"
            /></span>
          </li>
        </ul>
      </div>
      <div class="demo-tile demo-time" data-reveal data-visual>
        <div class="demo-meta">
          <span>02 / {{ tr("Horários") }}</span
          ><span>{{ tr("Exemplo") }}</span>
        </div>
        <CalendarDays
          :size="30"
          :stroke-width="1.2"
          aria-hidden="true"
          class="demo-calendar"
        />
        <p class="demo-question">{{ tr("Quando nos encontramos?") }}</p>
        <ul class="demo-times">
          <li>{{ tr("Sexta, 15h–18h") }}</li>
          <li>{{ tr("Sábado, 10h–12h") }}</li>
          <li>{{ tr("Domingo, 9h") }}</li>
        </ul>
      </div>
      <div class="demo-tile demo-share" data-reveal>
        <Link :size="32" :stroke-width="1.3" aria-hidden="true" />
        <p>{{ tr("Um link. Todo o grupo.") }}</p>
        <span>{{ tr("Crie. Compartilhe. Decida.") }}</span>
      </div>
      <div class="demo-tile demo-results" data-reveal data-visual>
        <div class="demo-meta">
          <span>03 / {{ tr("Resultados") }}</span
          ><span>{{ tr("Exemplo") }}</span>
        </div>
        <p class="demo-question">{{ tr("A escolha do grupo") }}</p>
        <ul class="demo-bars">
          <li
            v-for="(option, i) in sampleOptions"
            :key="option"
            data-reveal
            :style="{ '--reveal-delay': `${i * 80}ms` }"
          >
            <div>
              <span>{{ tr(option) }}</span><span>{{
                percentLabel([0.25, 0.6, 0.15][i]!)
              }}</span>
            </div>
            <div class="demo-track" aria-hidden="true">
              <span :style="{ width: `${[25, 60, 15][i]}%` }"></span>
            </div>
          </li>
        </ul>
      </div>
    </div>
  </section>
  <section id="about" class="landing-about" aria-labelledby="about-title">
    <div class="landing-wrap wrap">
      <div class="landing-section-heading" data-reveal>
        <span class="section-index" aria-hidden="true">01 /</span>
        <h2 id="about-title">{{ tr("Quem criou e outros projetos") }}</h2>
      </div>
      <div class="creator-stage" data-reveal>
        <div class="creator-layer layer-one" aria-hidden="true"></div>
        <div class="creator-layer layer-two" aria-hidden="true"></div>
        <article class="creator-card" aria-labelledby="creator-title">
          <h3 id="creator-title">{{ tr("Quem está por trás do Pollfy") }}</h3>
          <div class="creator-content">
            <div class="creator-identity" data-reveal>
              <img
                v-if="!photoFailed"
                src="/images/steven-github.jpg"
                :alt="tr('Foto de steven-dev')"
                width="184"
                height="184"
                loading="lazy"
                decoding="async"
                @error="photoFailed = true"
              />
              <strong>steven-dev</strong
              ><span>{{ tr("Estudante · Programador") }}</span>
              <nav
                class="creator-socials"
                :aria-label="tr('Perfis de steven-dev')"
              >
                <a :href="github" target="_blank" rel="noopener noreferrer"
                  >GitHub</a
                ><a :href="linkedin" target="_blank" rel="noopener noreferrer"
                  >LinkedIn</a
                >
              </nav>
            </div>
            <div class="creator-bio" data-reveal>
              <p>
                {{
                  tr(
                    "Sou Steven, estudante do terceiro ano de Sistemas de Informação na Universidade Federal do Rio Grande (FURG). Há dois anos, transformo o que aprendo em projetos de programação, conectando os estudos à prática e desenvolvendo minhas habilidades a cada nova ideia.",
                  )
                }}
              </p>
            </div>
          </div>
        </article>
      </div>
      <div
        class="project-grid"
        role="group"
        :aria-label="tr('Projetos de steven-dev')"
      >
        <article class="project-card project-linked" data-reveal>
          <div class="project-top">
            <Dumbbell :size="28" :stroke-width="1.4" aria-hidden="true" /><span
              class="project-status"
              ><span aria-hidden="true"></span
              >{{ tr("Em desenvolvimento") }}</span
            >
          </div>
          <h3>Liftwork</h3>
          <p>
            {{
              tr(
                "Sistema para organizar treinos, registrar atividades e analisar o progresso do usuário.",
              )
            }}
          </p>
          <a href="https://github.com/steven-dev8/liftwork" class="project-link"
            >{{ tr("Ver no GitHub")
            }}<ArrowUpRight :size="19" aria-hidden="true"
          /></a>
        </article>
        <article class="project-card" data-reveal>
          <div class="project-top">
            <Server :size="28" :stroke-width="1.4" aria-hidden="true" />
          </div>
          <h3>Gorim Web</h3>
          <p>
            {{
              tr(
                "Reimplementação do projeto com tecnologias mais atuais e atuação na manutenção da infraestrutura do servidor.",
              )
            }}
          </p>
        </article>
      </div>
    </div>
  </section>
  <footer class="landing-footer">
    <div class="landing-wrap wrap">
      <div class="landing-footer-top">
        <p>
          <span>©</span> {{ tr("Criado por") }}
          <a :href="github" target="_blank" rel="noopener noreferrer"
            >steven-dev</a
          >
        </p>
        <nav :aria-label="tr('Perfis de steven-dev')">
          <a :href="github" target="_blank" rel="noopener noreferrer"
            >GitHub<ArrowUpRight :size="16" aria-hidden="true" /></a
          ><a :href="linkedin" target="_blank" rel="noopener noreferrer"
            >LinkedIn<ArrowUpRight :size="16" aria-hidden="true"
          /></a>
        </nav>
        <button
          class="icon-button footer-top-button"
          type="button"
          :aria-label="tr('Voltar ao topo')"
          @click="top"
        >
          <ArrowUp :size="22" aria-hidden="true" />
        </button>
      </div>
      <div class="footer-wordmark" data-reveal>Pollfy</div>
    </div>
  </footer>
</template>
