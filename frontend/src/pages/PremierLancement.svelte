<script lang="ts">
  // Premier lancement de la version installée : choix du dossier des données.
  import { FolderInput, FolderOpen, Loader2, Sparkles } from '@lucide/svelte'
  import logo from '../assets/logo.svg'
  import { Api } from '../lib/api'
  import { demarrerDecouverte } from '../lib/decouverte'
  import { notify } from '../lib/state.svelte'

  let defaut = $state('')
  let enCours = $state(false)
  void Api.StockageParDefaut().then((d) => (defaut = d))

  async function definir(dir: string) {
    if (!dir) return
    enCours = true
    try {
      await Api.DefinirStockage(dir)
      location.reload()
    } catch (e) {
      notify(String(e), 'error')
      enCours = false
    }
  }
</script>

<div class="mx-auto mt-6 max-w-2xl space-y-4">
  <div class="flex items-center gap-3">
    <img src={logo} alt="" class="size-12 rounded-[12px] shadow-sm" />
    <div>
      <h1 class="text-[20px] font-semibold">Bienvenue dans Organ'act</h1>
      <p class="text-[13.5px] text-muted">Avant de commencer, choisissez où ranger vos actes.</p>
    </div>
  </div>

  <div class="card space-y-4 p-6 text-[13.5px]">
    <p>
      Organ'act range les actes, leurs pièces jointes et sa base dans un dossier de ce poste. Choisissez un dossier
      <span class="font-medium">sauvegardé</span> si possible (dossier de l'établissement, serveur). Vous pourrez le déplacer plus tard depuis « Paramètres », sans perdre vos actes.
    </p>
    <button class="btn btn-primary w-full justify-start" disabled={enCours || !defaut} onclick={() => definir(defaut)}>
      {#if enCours}<Loader2 size={16} class="animate-spin" />{:else}<FolderInput size={16} />{/if}
      <span class="min-w-0 truncate">Utiliser <span class="font-mono">{defaut}</span></span>
    </button>
    <button class="btn btn-secondary w-full justify-start" disabled={enCours} onclick={async () => definir(await Api.ChoisirDossierStockage())}>
      <FolderOpen size={16} />Choisir un autre dossier…
    </button>
    <p class="hint">
      Vous utilisiez déjà la version portable (organact.exe décompressé d'un ZIP) ? Choisissez le dossier qui contenait organact.exe : Organ'act reprend vos actes tels quels.
    </p>
  </div>

  <div class="card flex items-center gap-3 p-5 text-[13.5px]">
    <Sparkles size={18} class="shrink-0 text-primary" />
    <p class="flex-1">Envie d'essayer d'abord ? Le mode découverte ouvre Organ'act sur des actes fictifs.</p>
    <button class="btn btn-secondary" disabled={enCours} onclick={demarrerDecouverte}>Découvrir</button>
  </div>
</div>
