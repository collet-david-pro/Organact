<script lang="ts">
  // Signatures : images PNG apposables sur les PDF (chef d'établissement,
  // délégataires). Ajouter ou supprimer une signature exige le mot de passe ;
  // l'apposer, non (le logiciel est local au poste).
  import { ImagePlus, KeyRound, Lock, PenLine, Plus, Trash2 } from '@lucide/svelte'
  import { Api, dateFr } from '../lib/api'
  import EmptyState from '../lib/components/EmptyState.svelte'
  import Modal from '../lib/components/Modal.svelte'
  import PageHeader from '../lib/components/PageHeader.svelte'
  import { urlSignature } from '../lib/pdf'
  import { notify } from '../lib/state.svelte'
  import { store } from '../lib/wailsjs/go/models'

  let protegees = $state<boolean | null>(null)
  let signataires = $state<store.Signataire[]>([])
  let version = $state(0) // force le rechargement des images

  // Mot de passe (création ou changement)
  let mdpOuvert = $state(false)
  let ancien = $state('')
  let nouveau = $state('')
  let confirmation = $state('')

  // Ajout
  let ajoutOuvert = $state(false)
  let nom = $state('')
  let fonction = $state('')
  let image = $state('')
  let valideDu = $state('')
  let valideAu = $state('')
  let mdpAjout = $state('')
  let type = $state<'signature' | 'tampon'>('signature')

  // Suppression
  let aSupprimer = $state<store.Signataire | null>(null)
  let supOuvert = $state(false)
  let mdpSuppression = $state('')

  async function charger() {
    try {
      protegees = await Api.SignaturesProtegees()
      signataires = await Api.ListeSignataires()
      version++
    } catch (e) {
      notify(String(e), 'error')
    }
  }
  void charger()

  async function definirMdp() {
    if (nouveau !== confirmation) return notify('Les deux saisies du mot de passe ne correspondent pas', 'error')
    try {
      await Api.DefinirMotDePasse(ancien, nouveau)
      notify('Mot de passe des signatures enregistré')
      mdpOuvert = false
      ancien = nouveau = confirmation = ''
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function choisirImage() {
    const p = await Api.ChoisirImageSignature()
    if (p) image = p
  }

  async function ajouter() {
    try {
      const avertissement = await Api.AjouterSignataire(mdpAjout, { nom, fonction, image, valideDu: type === 'tampon' ? '' : valideDu, valideAu: type === 'tampon' ? '' : valideAu, type })
      notify(type === 'tampon' ? `Tampon « ${nom} » enregistré` : `Signature de ${nom} enregistrée`)
      if (avertissement) notify(avertissement, 'info')
      ajoutOuvert = false
      nom = fonction = image = valideDu = valideAu = mdpAjout = ''
      type = 'signature'
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }

  async function supprimer() {
    if (!aSupprimer) return
    try {
      await Api.SupprimerSignataire(mdpSuppression, aSupprimer.id)
      notify(`Signature de ${aSupprimer.nom} supprimée`)
      supOuvert = false
      mdpSuppression = ''
      await charger()
    } catch (e) {
      notify(String(e), 'error')
    }
  }
</script>

<PageHeader title="Signatures" subtitle="Images de signature (PNG transparent) à apposer sur les contrats et autres PDF.">
  {#snippet actions()}
    {#if protegees}
      <button class="btn btn-secondary" onclick={() => (mdpOuvert = true)}><KeyRound size={16} />Changer le mot de passe</button>
      <button class="btn btn-primary" onclick={() => (ajoutOuvert = true)}><Plus size={16} />Ajouter une signature</button>
    {/if}
  {/snippet}
</PageHeader>

{#if protegees === false}
  <div class="card">
    <EmptyState icon={Lock} title="Protégez d'abord les signatures" text="Un mot de passe sera demandé pour ajouter ou supprimer une signature. Il n'est pas demandé pour l'apposer sur un document.">
      <button class="btn btn-primary" onclick={() => (mdpOuvert = true)}><KeyRound size={16} />Définir le mot de passe</button>
    </EmptyState>
  </div>
{:else if protegees && signataires.length === 0}
  <div class="card">
    <EmptyState icon={PenLine} title="Aucune signature" text="Ajoutez la signature du chef d'établissement, puis celles des délégataires.">
      <button class="btn btn-primary" onclick={() => (ajoutOuvert = true)}><Plus size={16} />Ajouter une signature</button>
    </EmptyState>
  </div>
{:else}
  <div class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
    {#each signataires as s (s.id)}
      <div class="card p-4">
        <div class="damier mb-3 flex h-28 items-center justify-center rounded-control">
          {#key version}<img src={urlSignature(s.id)} alt="Signature de {s.nom}" class="max-h-24 max-w-[90%]" />{/key}
        </div>
        <div class="flex items-start justify-between gap-2">
          <div>
            <p class="font-semibold">{s.nom} {#if s.type === 'tampon'}<span class="badge badge-info">tampon</span>{/if}</p>
            <p class="text-[12.5px] text-muted">{s.fonction}</p>
            {#if s.valideDu || s.valideAu}
              <p class="mt-1 text-[12px]">Délégation {s.valideDu ? `du ${dateFr(s.valideDu)}` : ''} {s.valideAu ? `au ${dateFr(s.valideAu)}` : ''}</p>
            {/if}
          </div>
          <button class="btn btn-danger-ghost btn-icon btn-sm" title="Supprimer" onclick={() => { aSupprimer = s; supOuvert = true }}><Trash2 size={15} /></button>
        </div>
      </div>
    {/each}
  </div>
{/if}

<Modal bind:open={mdpOuvert} title={protegees ? 'Changer le mot de passe' : 'Définir le mot de passe'} size="sm">
  <div class="space-y-3">
    {#if protegees}<div><label class="label" for="ancien">Mot de passe actuel</label><input id="ancien" class="input" type="password" bind:value={ancien} /></div>{/if}
    <div><label class="label" for="nouveau">Nouveau mot de passe</label><input id="nouveau" class="input" type="password" bind:value={nouveau} /><p class="hint">6 caractères au moins.</p></div>
    <div><label class="label" for="confirmation">Confirmation</label><input id="confirmation" class="input" type="password" bind:value={confirmation} /></div>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (mdpOuvert = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={nouveau.length < 6} onclick={definirMdp}>Enregistrer</button>
  {/snippet}
</Modal>

<Modal bind:open={ajoutOuvert} title="Ajouter une signature ou un tampon" size="md">
  <div class="space-y-3">
    <div class="segmented">
      <button aria-pressed={type === 'signature'} onclick={() => (type = 'signature')}>Signature</button>
      <button aria-pressed={type === 'tampon'} onclick={() => (type = 'tampon')}>Tampon de l'établissement</button>
    </div>
    <div class="grid grid-cols-2 gap-3">
      <div><label class="label" for="nom">{type === 'tampon' ? 'Nom du tampon' : 'Nom'}</label><input id="nom" class="input" bind:value={nom} placeholder={type === 'tampon' ? 'Cachet du collège' : 'Prénom Nom'} /></div>
      <div><label class="label" for="fonction">{type === 'tampon' ? 'Précision (facultatif)' : 'Fonction'}</label><input id="fonction" class="input" bind:value={fonction} placeholder={type === 'tampon' ? 'Rond, encre bleue…' : 'Principal, adjoint…'} /></div>
    </div>
    <div>
      <p class="label">Image</p>
      <button class="btn btn-secondary w-full justify-start" onclick={choisirImage}><ImagePlus size={16} />{image ? image.split(/[\\/]/).pop() : 'Choisir un fichier PNG transparent…'}</button>
    </div>
    {#if type === 'signature'}
    <div>
      <p class="label">Délégation (facultatif)</p>
      <div class="grid grid-cols-2 gap-3">
        <input class="input" type="date" bind:value={valideDu} title="Valide à partir du" />
        <input class="input" type="date" bind:value={valideAu} title="Valide jusqu'au" />
      </div>
      <p class="hint">Hors de cette période, la signature ne peut pas être apposée.</p>
    </div>
    {/if}
    <div><label class="label" for="mdp-ajout">Mot de passe des signatures</label><input id="mdp-ajout" class="input" type="password" bind:value={mdpAjout} /></div>
  </div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (ajoutOuvert = false)}>Annuler</button>
    <button class="btn btn-primary" disabled={!nom || !image || !mdpAjout} onclick={ajouter}>Enregistrer</button>
  {/snippet}
</Modal>

<Modal bind:open={supOuvert} title="Supprimer la signature" subtitle={aSupprimer?.nom} size="sm">
  <div><label class="label" for="mdp-sup">Mot de passe des signatures</label><input id="mdp-sup" class="input" type="password" bind:value={mdpSuppression} /></div>
  {#snippet footer()}
    <button class="btn btn-secondary" onclick={() => (supOuvert = false)}>Annuler</button>
    <button class="btn btn-danger" disabled={!mdpSuppression} onclick={supprimer}>Supprimer</button>
  {/snippet}
</Modal>

<style>
  .damier {
    background-color: #fff;
    background-image: linear-gradient(45deg, #eef0f4 25%, transparent 25%), linear-gradient(-45deg, #eef0f4 25%, transparent 25%),
      linear-gradient(45deg, transparent 75%, #eef0f4 75%), linear-gradient(-45deg, transparent 75%, #eef0f4 75%);
    background-size: 12px 12px;
    background-position: 0 0, 0 6px, 6px -6px, -6px 0;
  }
</style>
