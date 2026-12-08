<script lang="ts">
  // Séances du conseil d'administration et de la commission permanente,
  // déduites des actes : actes de chaque séance, procès-verbal, PDF complet.
  import { CalendarDays, ChevronDown, ChevronRight, FileStack, FileText, Loader2, Paperclip } from '@lucide/svelte'
  import { Api, dateFr, filtreVide, type ActeResume } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { navigate, notify, ouvrirApercu } from '../lib/state.svelte'
  import { store } from '../lib/wailsjs/go/models'

  let annees = $state<string[]>([])
  let annee = $state('')
  let seances = $state<store.SeanceResume[]>([])
  let charge = $state(false)
  let ouverte = $state(0)
  let actes = $state<ActeResume[]>([])
  let enCours = $state(0)

  void Api.GetAnnees().then((a) => {
    annees = a
    annee = a[0] ?? ''
  })

  $effect(() => {
    void charger(annee)
  })

  async function charger(a: string) {
    try {
      seances = await Api.ListeSeances(a)
      charge = true
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function basculer(id: number) {
    if (ouverte === id) {
      ouverte = 0
      return
    }
    ouverte = id
    actes = (await Api.ListeActes({ ...filtreVide(), seanceId: id })).reverse()
  }

  async function joindrePV(s: store.SeanceResume) {
    const chemin = await Api.ChoisirFichier(`Procès-verbal de la séance n° ${s.numero}`)
    if (!chemin) return
    try {
      await Api.JoindrePV(s.id, chemin)
      notify('Procès-verbal joint à la séance')
      await charger(annee)
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function pdf(s: store.SeanceResume) {
    enCours = s.id
    try {
      const nom = await Api.PDFSeance(s.id)
      notify(`PDF de la séance enregistré dans Exports : ${nom}`)
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = 0
    }
  }

  const organes: Record<string, string> = { CA: "Conseil d'administration", CP: 'Commission permanente' }
</script>

<PageHeader title="Séances" subtitle="Les actes de chaque séance du conseil d'administration ou de la commission permanente, réunis en un seul PDF.">
  {#snippet actions()}
    <select class="input w-44" bind:value={annee}>
      {#each annees as a}<option value={a}>{a}</option>{/each}
      <option value="">Toutes les années</option>
    </select>
  {/snippet}
</PageHeader>

{#if charge && seances.length === 0}
  <div class="card"><EmptyState icon={CalendarDays} title="Aucune séance" text="Les séances apparaissent quand des actes du conseil d'administration ou de la commission permanente sont ajoutés." /></div>
{:else}
  <div class="card divide-y divide-line">
    {#each seances as s (s.id)}
      <div>
        <div class="flex items-center gap-3 px-5 py-3 text-[13px]">
          <button class="flex min-w-0 flex-1 cursor-pointer items-center gap-3 text-left" onclick={() => basculer(s.id)}>
            {#if ouverte === s.id}<ChevronDown size={16} class="text-muted" />{:else}<ChevronRight size={16} class="text-muted" />{/if}
            <div class="min-w-0">
              <p class="font-semibold">{organes[s.emetteur] ?? s.emetteur} · séance n° {s.numero}</p>
              <p class="text-[12px] text-muted">
                {s.reunieLe ? `réunie le ${dateFr(s.reunieLe)}` : s.annee}{s.presidence ? ` · présidence : ${s.presidence}` : ''}
              </p>
            </div>
          </button>
          <span class="badge badge-neutral">{s.nbActes} acte(s)</span>
          {#if s.pvId}
            <button class="btn btn-ghost btn-sm" onclick={() => ouvrirApercu(s.pvId, 'Procès-verbal.pdf')}><FileText size={14} />PV</button>
          {:else}
            <button class="btn btn-ghost btn-sm" onclick={() => joindrePV(s)} title="Joindre le fichier du procès-verbal"><Paperclip size={14} />Joindre le PV</button>
          {/if}
          <button class="btn btn-secondary btn-sm" disabled={enCours !== 0} onclick={() => pdf(s)}>
            {#if enCours === s.id}<Loader2 size={14} class="animate-spin" />{:else}<FileStack size={14} />{/if}PDF de la séance
          </button>
        </div>
        {#if ouverte === s.id}
          <ul class="border-t border-line bg-surface-2/40">
            {#each actes as a (a.id)}
              <li>
                <button class="flex w-full cursor-pointer items-center gap-3 px-12 py-2 text-left text-[13px] hover:bg-surface-2" onclick={() => navigate('acte', { acteId: a.id })}>
                  <span class="w-14 shrink-0 font-semibold">n° {a.numero}</span>
                  <span class="min-w-0 flex-1 truncate">{a.titre || a.objet}</span>
                  <span class="text-[12px] text-muted">{a.categorie}</span>
                </button>
              </li>
            {/each}
          </ul>
        {/if}
      </div>
    {/each}
  </div>
{/if}
