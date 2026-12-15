<script lang="ts">
  // Premier lancement après une mise à jour d'Organ'act qui change le format
  // de la base : rien n'est touché avant l'accord de l'utilisateur. Une
  // sauvegarde complète est proposée d'abord, puis la conversion.
  import { CheckCircle2, DatabaseBackup, Loader2, Megaphone, RefreshCw, ShieldCheck } from '@lucide/svelte'
  import logo from '../assets/logo.svg'
  import { Api } from '../lib/api'
  import { confirm, notify } from '../lib/state.svelte'
  import type { ged } from '../lib/wailsjs/go/models'

  // format : format de la base à convertir (les changements qui touchent
  // l'utilisateur sont annoncés selon le format de départ).
  let { version, stockage, format = 0 }: { version: string; stockage: string; format?: number } = $props()

  let enCours = $state<'' | 'sauvegarde' | 'conversion'>('')
  let sauvegarde = $state<{ chemin: string; m: ged.ManifesteSauvegarde } | null>(null)

  async function sauvegarder() {
    const dest = await Api.ChoisirDestinationSauvegarde()
    if (!dest) return
    enCours = 'sauvegarde'
    try {
      const m = await Api.SauvegarderAvantConversion(dest)
      sauvegarde = { chemin: dest.toLowerCase().endsWith('.zip') ? dest : `${dest}.zip`, m }
    } catch (e) {
      notify(String(e), 'error')
    } finally {
      enCours = ''
    }
  }

  async function convertir() {
    if (!sauvegarde) {
      const ok = await confirm({
        title: 'Convertir sans sauvegarde complète ?',
        message:
          "Une copie de la base est gardée automatiquement, mais pas des documents. Une sauvegarde complète (base et documents, en un fichier) permet de tout retrouver, même sur un autre poste ou avec l'ancienne version.",
        confirmLabel: 'Convertir quand même',
      })
      if (!ok) return
    }
    enCours = 'conversion'
    try {
      const c = await Api.ConvertirBase()
      sessionStorage.setItem(
        'organact-message',
        `Données converties pour la version ${version}. Copie de la base d'avant : ${c?.copie.split(/[\\/]/).pop() ?? 'dans les sauvegardes'}.`,
      )
      location.reload()
    } catch (e) {
      notify(String(e), 'error')
      enCours = ''
    }
  }
</script>

<div class="mx-auto mt-6 max-w-2xl space-y-4">
  <div class="flex items-center gap-3">
    <img src={logo} alt="" class="size-12 rounded-[12px] shadow-sm" />
    <div>
      <h1 class="text-[20px] font-semibold">Organ'act a été mis à jour</h1>
      <p class="text-[13.5px] text-muted">Version {version} : vos données doivent être converties avant de les ouvrir.</p>
    </div>
  </div>

  <div class="card space-y-3 p-6 text-[13.5px]">
    <p>
      Cette version range certaines informations différemment. La conversion de la base prend quelques
      secondes ; vos documents ne sont pas modifiés.
    </p>
    <p class="flex items-start gap-2 text-muted">
      <ShieldCheck size={16} class="mt-0.5 shrink-0 text-success" />
      Une copie de la base d'avant la conversion est gardée automatiquement dans le dossier des sauvegardes. Une fois convertie, la base ne s'ouvre plus avec
      les versions précédentes d'Organ'act.
    </p>
    <p class="font-mono text-[12px] break-all text-muted">{stockage}</p>
  </div>

  {#if format > 0 && format < 10}
    <div class="card space-y-2 p-6 text-[13.5px]">
      <h2 class="section-title flex items-center gap-2"><Megaphone size={16} />Ce qui change : un acte déposé est affiché</h2>
      <p class="text-muted">
        Les statuts « importé » et « affichable » disparaissent : un acte est affiché ou archivé. Sa date d'affichage est calculée d'après la date de séance
        (le jour même pour un acte non transmis, 15 jours après pour un acte transmis, 30 jours après pour le budget initial), et il rejoint le dossier public à
        cette date. Un acte classé sans suite est archivé avec ce motif.
      </p>
      <p class="alert alert-warning text-[13px]">
        Les actes encore « importés » ou « affichables » passeront en « affiché » à leur date d'import. Si un dossier public est configuré, ils y seront publiés
        dès l'ouverture. Les actes déjà affichés gardent leur date.
      </p>
    </div>
  {/if}

  <div class="card space-y-3 p-6 text-[13.5px]">
    <h2 class="section-title flex items-center gap-2"><DatabaseBackup size={16} />1. Sauvegarde complète (recommandé)</h2>
    <p class="text-muted">
      Un seul fichier avec la base telle qu'elle est aujourd'hui, tous les documents et les signatures : à garder sur une clé USB ou un serveur. Il se restaure
      avec cette version (il sera alors converti), ou avec la version précédente.
    </p>
    {#if sauvegarde}
      <p class="alert alert-success flex items-start gap-2">
        <CheckCircle2 size={16} class="mt-0.5 shrink-0" />
        <span>Sauvegarde enregistrée : {sauvegarde.m.actes} acte(s), {sauvegarde.m.documents} document(s).<br /><span class="font-mono text-[12px] break-all">{sauvegarde.chemin}</span></span>
      </p>
    {/if}
    <button class="btn btn-secondary" disabled={enCours !== ''} onclick={sauvegarder}>
      {#if enCours === 'sauvegarde'}<Loader2 size={16} class="animate-spin" />Sauvegarde…{:else}<DatabaseBackup size={16} />{sauvegarde ? 'Faire une autre sauvegarde…' : 'Faire une sauvegarde complète…'}{/if}
    </button>
  </div>

  <div class="card space-y-3 p-6 text-[13.5px]">
    <h2 class="section-title flex items-center gap-2"><RefreshCw size={16} />2. Conversion</h2>
    <button class="btn btn-primary" disabled={enCours !== ''} onclick={convertir}>
      {#if enCours === 'conversion'}<Loader2 size={16} class="animate-spin" />Conversion…{:else}<RefreshCw size={16} />Convertir et ouvrir mes données{/if}
    </button>
  </div>
</div>
