// Mode découverte : des actes fictifs remplacent le temps d'un essai les
// vraies données, qui ne sont pas touchées. La page est rechargée pour que
// toutes les vues repartent des nouvelles données.
import { Api } from './api'
import { confirm, notify } from './state.svelte'

export async function demarrerDecouverte() {
  const ok = await confirm({
    title: 'Mode découverte',
    message:
      "Organ'act s'ouvre sur une quinzaine d'actes fictifs d'un établissement inventé. Essayez tout librement : affichage, pièces jointes, signature, PDF combiné… Vos vrais actes ne sont ni affichés ni modifiés. En quittant le mode découverte, les exemples sont effacés et vos données reviennent.",
    confirmLabel: 'Découvrir',
  })
  if (!ok) return
  try {
    await Api.DemarrerDecouverte()
    location.reload()
  } catch (e) {
    notify(String(e), 'error')
  }
}

export async function quitterDecouverte() {
  try {
    await Api.QuitterDecouverte()
    location.reload()
  } catch (e) {
    notify(String(e), 'error')
  }
}
