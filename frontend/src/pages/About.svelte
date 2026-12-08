<script lang="ts">
  // À propos : version, licence, dossier de stockage.
  import { Api, type AppInfo } from '../lib/api'
  import PageHeader from '../lib/components/PageHeader.svelte'

  let info = $state<AppInfo | null>(null)
  void Api.GetAppInfo().then((i) => (info = i))
</script>

<PageHeader title="À propos" />

<div class="card max-w-2xl space-y-3 p-6 text-[13.5px]">
  <p><span class="font-semibold">Organ'act</span> version {info?.version}</p>
  <p class="text-muted">
    Rangement et suivi des actes administratifs issus de Dém'Act. Fonctionne entièrement hors ligne : aucune donnée ne quitte ce poste.
  </p>
  <p>Logiciel libre distribué sous licence MIT.</p>
  <p class="text-muted">Dossier de stockage : <span class="font-mono text-ink">{info?.stockage}</span></p>
</div>
