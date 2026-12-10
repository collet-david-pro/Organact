// Maquette des services Go (window.go.app.App) avec des données FICTIVES,
// pour produire les captures de docs/images sans lancer l'application
// (voir docs/captures/capture.mjs). Établissement, UAI, personnes et actes
// sont inventés.
;(function () {
  const theme = new URLSearchParams(location.search).get('theme') || 'light'
  try {
    localStorage.setItem('theme', theme)
  } catch (e) {}

  const UAI = '0999999Z'
  const DOSSIER_PUBLIC = 'C:\\Users\\cmartin\\Nuage\\Actes publics'
  const LIEN_PUBLIC = 'https://nuage03.apps.education.fr/index.php/s/Xr7tQp2LmZ9cKb4'
  const categories = [
    'Budget et Finances', 'Contrats et Marchés', 'Conventions', 'Voyages scolaires', 'Dons', 'Délégations de signature',
    'Personnel et RH', 'Protocoles et Projets', 'Règlements et Chartes', 'Vie du CA', 'Documents annexes', 'À ranger',
  ].map((nom, i) => ({ id: i + 1, nom, ordre: i }))
  const cat = (nom) => categories.find((c) => c.nom === nom).id

  // id, année, n°, émetteur, TR, objet, catégorie, séance, date, PJ attendues, PJ présentes, statut, affiché le, proposition
  const defs = [
    [1, '2026-2027', '18', 'CA', true, 'Passation de conventions, de contrats et de marchés', 'Contrats et Marchés', 2, '2026-11-12', 2, 2, 'affichable', '', ''],
    [2, '2026-2027', '17', 'CA', true, 'Budget initial', 'Budget et Finances', 2, '2026-11-12', 3, 3, 'affiche', '2026-11-30', ''],
    [3, '2026-2027', '16', 'CA', false, "Tarifs des ventes des produits et de prestations de services réalisés par l'établissement", 'Règlements et Chartes', 2, '2026-11-12', 1, 1, 'importe', '', 'affichable'],
    [4, '2026-2027', '15', 'CA', true, 'Financement des voyages scolaires', 'Voyages scolaires', 2, '2026-11-12', 2, 1, 'importe', '', ''],
    [5, '2026-2027', '14', 'CA', false, 'Acceptation de dons et legs', 'Dons', 2, '2026-11-12', 1, 1, 'importe', '', 'affichable'],
    [6, '2026-2027', '12', 'CA', true, 'Passation de conventions, de contrats et de marchés', 'Conventions', 1, '2026-10-08', 1, 0, 'importe', '', ''],
    [7, '2026-2027', '11', 'CA', true, 'Règlement intérieur (avec ou sans modification)', 'Règlements et Chartes', 1, '2026-10-08', 1, 1, 'affiche', '2026-10-20', ''],
    [8, '2026-2027', '9', 'CE', false, 'Délégation de signature', 'Délégations de signature', 0, '', 1, 1, 'affiche', '2026-09-03', ''],
    [9, '2026-2027', '4-1', 'CA', true, 'Passation de conventions, de contrats et de marchés', 'Conventions', 1, '2026-10-08', 1, 1, 'affichable', '', ''],
    [10, '2025-2026', '49', 'CA', true, 'Décision budgétaire modificative soumise au vote', 'Budget et Finances', 5, '2026-06-29', 2, 2, 'affiche', '2026-07-15', ''],
    [11, '2025-2026', '41', 'CA', true, 'Compte financier', 'Budget et Finances', 4, '2026-04-09', 1, 1, 'affiche', '2026-05-12', ''],
    [12, '2025-2026', '33', 'CA', true, "Projet d'établissement", 'Protocoles et Projets', 2, '2025-11-25', 1, 1, 'affiche', '2025-12-10', ''],
  ]
  const titres = {
    1: 'Contrat de maintenance des photocopieurs',
    6: "Convention d'utilisation du gymnase municipal",
    9: "Convention de partenariat avec l'association sportive",
  }
  const actes = defs.map(([id, annee, numero, emetteur, tr, objet, c, seance, date, pjA, pjP, statut, afficheLe, prop]) => ({
    id, uai: UAI, annee, numero, emetteur, transmissible: tr, objet, categorie: c, statut,
    seanceNumero: seance, seanceDate: date, pjAttendues: pjA, pjPresentes: pjP, aSonPdf: true, nbSuivi: tr ? 1 : 0,
    remplace: numero === '4-1' ? '4' : '', afficheLe, titre: titres[id] || objet,
    proposition: prop, propositionRaison: prop ? 'acte non transmissible, exécutoire dès sa signature' : '',
  }))

  const documents = [
    { id: 101, acteId: 1, role: 'acte', libelle: 'Acte', ordre: 0, nom: '2026-2027_18_0999999Z.pdf', infos: {} },
    { id: 102, acteId: 1, role: 'piece_jointe', libelle: 'Contrat de maintenance', ordre: 1, nom: 'PJ 1 - Contrat de maintenance.pdf', infos: {}, publique: true },
    { id: 103, acteId: 1, role: 'piece_jointe', libelle: 'Devis', ordre: 2, nom: 'PJ 2 - Devis.docx', infos: {} },
    { id: 104, acteId: 1, role: 'derive', libelle: 'Devis (PDF)', ordre: 2, nom: 'PJ 2 - Devis.pdf', infos: { source: 103 } },
    { id: 105, acteId: 1, role: 'recepisse', libelle: 'Récépissé de transmission', ordre: 0, nom: 'RT_2026-2027_18_0999999Z.pdf', infos: {} },
    {
      id: 106, acteId: 1, role: 'bordereau', libelle: "Bordereau d'instruction (autorité académique)", ordre: 0, nom: 'BIEN_20262027_18_0999999Z_261126101500.pdf',
      infos: {
        autorite: 'EN', autoriteNom: "RECTORAT DE L'ACADÉMIE D'EXEMPLE", decision: 'Validation avec observations',
        observations: ["La durée du contrat (4 ans) dépasse la durée habituelle : pensez à prévoir une clause de résiliation annuelle."],
      },
    },
  ]

  const fiche = (id) => {
    const a = actes.find((x) => x.id === id) || actes[0]
    const docs = documents.filter((d) => d.acteId === id)
    return {
      acte: {
        id: a.id, uai: UAI, annee: a.annee, numero: a.numero, emetteur: a.emetteur, transmissible: a.transmissible, objet: a.objet,
        seanceId: a.seanceNumero, remplace: a.remplace, pjAttendues: a.pjAttendues, statut: a.statut, afficheLe: a.afficheLe,
        afficheMode: a.afficheLe ? 'affichage' : '', publierNotifie: false, etatDemact: a.statut === 'affichable' ? 'Validé' : '', verseLe: '',
        notes: id === 1 ? 'Copie signée envoyée au prestataire le 15/11 ; original à classer au service intendance.' : '',
        deliberation: id === 1
          ? "Sur proposition du chef d'établissement, le conseil d'administration autorise la passation du contrat suivant :\n" + titres[1] + ', pour une durée de 4 ans à compter du 1er janvier 2027.'
          : '',
      },
      categorie: a.categorie,
      seance: a.seanceNumero ? { numero: a.seanceNumero, reunieLe: a.seanceDate, presidence: 'Camille Martin' } : null,
      etablissement: 'COLLÈGE DES TILLEULS',
      dossiers: id === 1 ? [{ id: 1, nom: 'Contrats de reprographie', description: '', nbActes: 2 }] : [],
      details: { vote: { Exprimes: 21, Pour: 20, Contre: 0, Abstentions: 1 }, champs: {} },
      documents: docs.length ? docs : [{ id: 900 + id, acteId: id, role: 'acte', libelle: 'Acte', ordre: 0, nom: `${a.annee}_${a.numero}_${UAI}.pdf`, infos: {} }],
      pjPresentes: a.pjPresentes,
      proposition: a.proposition ? { statut: a.proposition, raison: a.propositionRaison } : null,
      historique: id === 1
        ? [
            { quand: '2026-11-28 09:12:40', action: 'derive', details: 'PJ 1 - Contrat de maintenance - signé.pdf tiré de PJ 1 - Contrat de maintenance.pdf : signature de Camille Martin' },
            { quand: '2026-11-27 16:05:02', action: 'statut', details: 'statut : affichable' },
            { quand: '2026-11-26 10:24:11', action: 'import', details: "Bordereau d'instruction importé depuis C:\\Users\\cmartin\\Téléchargements\\BIEN_20262027_18_0999999Z_261126101500.pdf" },
            { quand: '2026-11-20 14:47:30', action: 'piece_jointe', details: 'pièce jointe ajoutée : Devis.docx' },
            { quand: '2026-11-20 14:47:29', action: 'piece_jointe', details: 'pièce jointe ajoutée : Contrat de maintenance.pdf' },
            { quand: '2026-11-18 11:30:05', action: 'import', details: 'acte importé depuis C:\\Users\\cmartin\\Téléchargements\\2026-2027_18_0999999Z.pdf' },
          ]
        : [],
      publication: {
        active: true, publie: a.statut === 'affiche', raison: a.statut === 'affiche' ? '' : "l'acte n'est pas encore affiché",
        dossier: `${a.annee}/${a.categorie}/${a.numero.padStart(3, '0')} - ${titres[a.id] || a.objet}`,
      },
    }
  }

  const dossierActes = { 1: [1, 4], 2: [4, 5, 9] }
  const filtrer = (f) =>
    actes.filter(
      (a) =>
        (!f.dossierId || (dossierActes[f.dossierId] || []).includes(a.id)) &&
        (!f.seanceId || (a.annee === '2026-2027' && a.seanceNumero === f.seanceId)) &&
        (!f.annee || a.annee === f.annee) &&
        (!f.categorieId || cat(a.categorie) === f.categorieId) &&
        (!f.statut || (f.statut === 'a_confirmer' ? a.proposition : a.statut === f.statut)) &&
        (!f.pjManquantes || a.pjPresentes < a.pjAttendues) &&
        (!f.texte || (a.objet + ' ' + (titres[a.id] || '')).toLowerCase().includes(f.texte.toLowerCase())),
    )

  const analyse = (n, type, libelle, objet, numero, emetteur, tr, seance, date, pj, theme, raison, extra = {}) => ({
    chemin: `/Téléchargements/${n}`, nomFichier: n, type, typeLibelle: libelle, cle: `${UAI}/2026-2027/${numero}`, annee: '2026-2027',
    numero, uai: UAI, etablissement: 'COLLÈGE DES TILLEULS', emetteur, categorie: tr === null ? '' : tr ? 'TR' : 'NTR', objet, seance,
    dateSeance: date, piecesJointes: pj, remplace: '', decision: '', theme, themeRaison: raison, empreinte: n, doublon: false, alertes: [], erreur: '',
    ...extra,
  })
  const analyses = [
    analyse('2026-2027_22_0999999Z.pdf', 'acte', 'Acte', 'Passation de conventions, de contrats et de marchés', '22', 'CA', true, 3, '14/01/2027', 1, 'Conventions', 'mot « convention » dans la délibération'),
    analyse('2026-2027_23_0999999Z.pdf', 'acte', 'Acte', 'Décision budgétaire modificative soumise au vote', '23', 'CA', true, 3, '14/01/2027', 2, 'Budget et Finances', "mot « budget » dans l'objet"),
    analyse('2026-2027_24_0999999Z.pdf', 'acte', 'Acte', 'Financement des voyages scolaires', '24', 'CA', true, 3, '14/01/2027', 1, 'Voyages scolaires', "mot « voyage » dans l'objet"),
    analyse('2026-2027_25_0999999Z.pdf', 'acte', 'Acte', 'Principe du séjour en Espagne', '25', 'CA', false, 3, '14/01/2027', 0, 'Voyages scolaires', "mot « principe » dans l'objet"),
    analyse('2026-2027_26_0999999Z.pdf', 'acte', 'Acte', 'Acceptation de dons et legs', '26', 'CA', false, 3, '14/01/2027', 1, 'Dons', "mot « dons » dans l'objet"),
    analyse('2026-2027_27_0999999Z.pdf', 'acte', 'Acte', 'Délégation de signature', '27', 'CE', false, 0, '', 0, 'Délégations de signature', "mot « delegation » dans l'objet"),
    analyse('2026-2027_22_0999999Z (1).pdf', 'acte', 'Acte', 'Passation de conventions, de contrats et de marchés', '22', 'CA', true, 3, '14/01/2027', 1, 'Conventions', 'mot « convention » dans la délibération', { doublon: true }),
    analyse('RT_2026-2027_22_0999999Z.pdf', 'recepisse', 'Récépissé de transmission', 'Passation de conventions, de contrats et de marchés', '22', 'CA', null, 0, '', -1, '', ''),
    analyse('BICT_20262027_23_0999999Z_270125093000.pdf', 'bordereau', "Bordereau d'instruction (collectivité)", 'Décision budgétaire modificative soumise au vote', '23', '', null, 3, '', -1, '', '', { decision: 'Validation' }),
  ]

  const regles = {
    categories: categories.map((c) => c.nom),
    regles: [
      { categorie: 'Voyages scolaires', motsCles: ['voyage', 'sejour', 'echange', 'principe', 'sortie'] },
      { categorie: 'Délégations de signature', motsCles: ['delegation'] },
      { categorie: 'Dons', motsCles: ['don=', 'dons=', 'legs'] },
      { categorie: 'Budget et Finances', motsCles: ['budget', 'compte financier', 'amortissement', 'dbm', 'fonds de roulement'] },
      { categorie: 'Règlements et Chartes', motsCles: ['reglement interieur', 'charte', 'tarif'] },
      { categorie: 'Conventions', motsCles: ['convention'] },
      { categorie: 'Contrats et Marchés', motsCles: ['contrat', 'marche', 'devis', 'maintenance', 'location'] },
    ],
    generiques: [
      { objet: 'Passation de conventions, de contrats et de marchés', defaut: 'Contrats et Marchés', lireDeliberation: true, possibles: ['Voyages scolaires', 'Conventions', 'Contrats et Marchés'] },
      { objet: "Tarifs des ventes des produits et de prestations de services réalisés par l'établissement", defaut: 'Règlements et Chartes', lireDeliberation: false, possibles: [] },
    ],
  }

  const nb = (nom) => actes.filter((a) => a.categorie === nom).length
  const reponses = {
    GetAppInfo: { version: '1.2.1', stockage: 'C:\\Organact', erreur: '', installee: false, aChoisir: false, decouverte: new URLSearchParams(location.search).has('decouverte'), aConvertir: new URLSearchParams(location.search).has('conversion') ? 8 : 0 },
    GetTableauDeBord: {
      total: 142, pjManquantes: 2, aConfirmer: 2, aAfficher: 2, aVerser: 0, anomalies: 0,
      derniereSauvegarde: new Date().toISOString().slice(0, 10), annees: ['2026-2027', '2025-2026', '2024-2025'],
    },
    ListeSeances: [
      { id: 2, uai: UAI, annee: '2026-2027', emetteur: 'CA', numero: 2, reunieLe: '2026-11-12', presidence: 'Camille Martin', nbActes: 6, pvId: 0 },
      { id: 1, uai: UAI, annee: '2026-2027', emetteur: 'CA', numero: 1, reunieLe: '2026-10-08', presidence: 'Camille Martin', nbActes: 4, pvId: 201 },
      { id: 3, uai: UAI, annee: '2026-2027', emetteur: 'CP', numero: 1, reunieLe: '2026-09-24', presidence: 'Camille Martin', nbActes: 2, pvId: 0 },
    ],
    ListeDossiers: [
      { id: 1, nom: 'Contrats de reprographie', description: 'Photocopieurs du collège et de la SEGPA', nbActes: 2 },
      { id: 2, nom: 'Voyage à Rome 2027', description: 'Principe, financement, conventions avec le transporteur', nbActes: 3 },
    ],
    ListeCorbeille: [],
    DocumentsAReconnaitre: { base: 1, documents: [] },
    GetOCR: { actif: true, aReconnaitre: 0, reconnus: 37, vides: 4, echecs: 0 },
    ActesACompleter: [
      { id: 4, numero: '15', annee: '2026-2027', objet: 'Financement des voyages scolaires', titre: 'Séjour linguistique à Édimbourg', manquantes: 1, score: 0, motsCommuns: [] },
      { id: 6, numero: '12', annee: '2026-2027', objet: 'Passation de conventions, de contrats et de marchés', titre: "Convention d'utilisation du gymnase municipal", manquantes: 1, score: 0, motsCommuns: [] },
    ],
    ChoisirPiecesRecues: ['C:\\Users\\cmartin\\Documents\\Scans\\Scan convention gymnase.pdf', 'C:\\Users\\cmartin\\Documents\\Scans\\IMG_2044.tif'],
    AnalyserPiecesRecues: [
      {
        jeton: 'a1', nom: 'Scan convention gymnase.pdf', ext: '.pdf', taille: 1843200, aLire: false,
        texte: "CONVENTION D'UTILISATION DU GYMNASE MUNICIPAL\nEntre la commune de Villefictive et le Collège des Tilleuls, pour les séances d'éducation physique et sportive.",
        propositions: [
          { id: 6, numero: '12', annee: '2026-2027', objet: 'Passation de conventions, de contrats et de marchés', titre: "Convention d'utilisation du gymnase municipal", manquantes: 1, score: 9.4, motsCommuns: ['gymnase', 'municipal', 'utilisation', 'convention'] },
        ],
      },
      {
        jeton: 'a2', nom: 'IMG_2044.tif', ext: '.tif', taille: 2621440, aLire: false,
        texte: 'DEVIS N° 2026-118\nTransport en autocar : séjour linguistique à Édimbourg, élèves de 4e, aller et retour avec traversée.',
        propositions: [
          { id: 4, numero: '15', annee: '2026-2027', objet: 'Financement des voyages scolaires', titre: 'Séjour linguistique à Édimbourg', manquantes: 1, score: 7.1, motsCommuns: ['sejour', 'linguistique', 'edimbourg', 'eleves'] },
        ],
      },
    ],
    PropositionsReclassement: [],
    GetIntegrite: { date: '2027-01-14 08:30', complet: false, fichiers: 412, duree: '6ms', anomalies: [] },
    VerifierIntegrite: { date: '2027-01-14 08:30', complet: false, fichiers: 412, duree: '6ms', anomalies: [] },
    ListeActes: (f) => filtrer(f || {}),
    GetAnnees: ['2026-2027', '2025-2026'],
    GetCategories: categories,
    FicheActe: (id) => fiche(id),
    GetMoteurConversion: 'Microsoft Word',
    SignaturesProtegees: true,
    ListeSignataires: [
      { id: 1, nom: 'Camille Martin', fonction: 'Principale', valideDu: '', valideAu: '' },
      { id: 2, nom: 'Alex Dupont', fonction: 'Principal adjoint', valideDu: '2026-09-01', valideAu: '2027-08-31' },
    ],
    ChoisirFichiers: analyses.map((a) => a.chemin),
    AnalyserFichiers: analyses,
    GetCategoriesDetail: categories.map((c) => ({ ...c, nbActes: nb(c.nom) * 7 + (c.nom === 'À ranger' ? 0 : 2), protegee: c.nom === 'À ranger' })),
    GetReglesClassement: regles,
    TesterClassement: { categorie: 'Contrats et Marchés', raison: 'mot « maintenance » dans la délibération' },
    GetEtablissements: [{ uai: UAI, nom: 'COLLÈGE DES TILLEULS', academie: "ACADÉMIE D'EXEMPLE", adresse: '', dossierPublic: DOSSIER_PUBLIC, lienPublic: LIEN_PUBLIC }],
    GetPublications: [
      {
        etablissement: { uai: UAI, nom: 'COLLÈGE DES TILLEULS', academie: "ACADÉMIE D'EXEMPLE", adresse: '', dossierPublic: DOSSIER_PUBLIC, lienPublic: LIEN_PUBLIC },
        fichiers: 58, erreur: '',
        rapport: { uai: UAI, dossier: DOSSIER_PUBLIC, date: '2027-01-14 08:31', actes: 41, fichiers: 58, ajoutes: 2, misAJour: 1, retires: 0, problemes: [] },
      },
    ],
    ListeSauvegardes: [
      { nom: 'organact-20270114-083012.db', date: '2027-01-14 08:30', taille: 2457600 },
      { nom: 'organact-20270113-081544.db', date: '2027-01-13 08:15', taille: 2441216 },
    ],
  }

  window.go = {
    app: {
      App: new Proxy({}, {
        get: (_, nom) => (...args) => {
          const r = reponses[nom]
          return Promise.resolve(typeof r === 'function' ? r(...args) : r === undefined ? null : JSON.parse(JSON.stringify(r)))
        },
      }),
    },
  }
  window.runtime = new Proxy({}, { get: () => () => {} })
})()
