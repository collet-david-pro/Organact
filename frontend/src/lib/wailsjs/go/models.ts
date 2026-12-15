export namespace app {
	
	export class ChoixActe {
	    cle: string;
	    libelle: string;
	
	    static createFrom(source: any = {}) {
	        return new ChoixActe(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cle = source["cle"];
	        this.libelle = source["libelle"];
	    }
	}
	export class Analyse {
	    chemin: string;
	    nomFichier: string;
	    type: string;
	    typeLibelle: string;
	    cle: string;
	    annee: string;
	    numero: string;
	    uai: string;
	    etablissement: string;
	    emetteur: string;
	    categorie: string;
	    objet: string;
	    seance: number;
	    dateSeance: string;
	    piecesJointes: number;
	    remplace: string;
	    decision: string;
	    theme: string;
	    themeRaison: string;
	    empreinte: string;
	    doublon: boolean;
	    alertes: string[];
	    erreur: string;
	    acte: string;
	    association: string;
	    actesDossier: ChoixActe[];
	
	    static createFrom(source: any = {}) {
	        return new Analyse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chemin = source["chemin"];
	        this.nomFichier = source["nomFichier"];
	        this.type = source["type"];
	        this.typeLibelle = source["typeLibelle"];
	        this.cle = source["cle"];
	        this.annee = source["annee"];
	        this.numero = source["numero"];
	        this.uai = source["uai"];
	        this.etablissement = source["etablissement"];
	        this.emetteur = source["emetteur"];
	        this.categorie = source["categorie"];
	        this.objet = source["objet"];
	        this.seance = source["seance"];
	        this.dateSeance = source["dateSeance"];
	        this.piecesJointes = source["piecesJointes"];
	        this.remplace = source["remplace"];
	        this.decision = source["decision"];
	        this.theme = source["theme"];
	        this.themeRaison = source["themeRaison"];
	        this.empreinte = source["empreinte"];
	        this.doublon = source["doublon"];
	        this.alertes = source["alertes"];
	        this.erreur = source["erreur"];
	        this.acte = source["acte"];
	        this.association = source["association"];
	        this.actesDossier = this.convertValues(source["actesDossier"], ChoixActe);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AppInfo {
	    version: string;
	    stockage: string;
	    erreur: string;
	    installee: boolean;
	    aChoisir: boolean;
	    decouverte: boolean;
	    aConvertir: number;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.stockage = source["stockage"];
	        this.erreur = source["erreur"];
	        this.installee = source["installee"];
	        this.aChoisir = source["aChoisir"];
	        this.decouverte = source["decouverte"];
	        this.aConvertir = source["aConvertir"];
	    }
	}
	export class CategorieDetail {
	    id: number;
	    nom: string;
	    ordre: number;
	    nbActes: number;
	    protegee: boolean;
	
	    static createFrom(source: any = {}) {
	        return new CategorieDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.ordre = source["ordre"];
	        this.nbActes = source["nbActes"];
	        this.protegee = source["protegee"];
	    }
	}
	
	export class Deplacement {
	    dossier: string;
	    reste: string;
	
	    static createFrom(source: any = {}) {
	        return new Deplacement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dossier = source["dossier"];
	        this.reste = source["reste"];
	    }
	}
	export class DocumentFiche {
	    id: number;
	    acteId: number;
	    seanceId: number;
	    ref: string;
	    role: string;
	    libelle: string;
	    ordre: number;
	    chemin: string;
	    nomOrigine: string;
	    sha256: string;
	    taille: number;
	    fichierModifieLe: string;
	    details: string;
	    importeLe: string;
	    publique: boolean;
	    lie: boolean;
	    nom: string;
	    infos: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new DocumentFiche(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.acteId = source["acteId"];
	        this.seanceId = source["seanceId"];
	        this.ref = source["ref"];
	        this.role = source["role"];
	        this.libelle = source["libelle"];
	        this.ordre = source["ordre"];
	        this.chemin = source["chemin"];
	        this.nomOrigine = source["nomOrigine"];
	        this.sha256 = source["sha256"];
	        this.taille = source["taille"];
	        this.fichierModifieLe = source["fichierModifieLe"];
	        this.details = source["details"];
	        this.importeLe = source["importeLe"];
	        this.publique = source["publique"];
	        this.lie = source["lie"];
	        this.nom = source["nom"];
	        this.infos = source["infos"];
	    }
	}
	export class DocumentOCR {
	    id: number;
	    nom: string;
	    ext: string;
	
	    static createFrom(source: any = {}) {
	        return new DocumentOCR(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.ext = source["ext"];
	    }
	}
	export class EtatDepot {
	    dossier: string;
	    fichiers: string[];
	    erreur: string;
	
	    static createFrom(source: any = {}) {
	        return new EtatDepot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dossier = source["dossier"];
	        this.fichiers = source["fichiers"];
	        this.erreur = source["erreur"];
	    }
	}
	export class EtatOCR {
	    actif: boolean;
	    aReconnaitre: number;
	    reconnus: number;
	    vides: number;
	    echecs: number;
	
	    static createFrom(source: any = {}) {
	        return new EtatOCR(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actif = source["actif"];
	        this.aReconnaitre = source["aReconnaitre"];
	        this.reconnus = source["reconnus"];
	        this.vides = source["vides"];
	        this.echecs = source["echecs"];
	    }
	}
	export class EtatPublication {
	    etablissement: store.Etablissement;
	    fichiers: number;
	    rapport?: ged.RapportPublication;
	    erreur: string;
	
	    static createFrom(source: any = {}) {
	        return new EtatPublication(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.etablissement = this.convertValues(source["etablissement"], store.Etablissement);
	        this.fichiers = source["fichiers"];
	        this.rapport = this.convertValues(source["rapport"], ged.RapportPublication);
	        this.erreur = source["erreur"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Export {
	    csv: string;
	    pdf: string;
	
	    static createFrom(source: any = {}) {
	        return new Export(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.csv = source["csv"];
	        this.pdf = source["pdf"];
	    }
	}
	export class Fiche {
	    acte: store.Acte;
	    categorie: string;
	    seance?: store.Seance;
	    etablissement: string;
	    details: Record<string, any>;
	    documents: DocumentFiche[];
	    pjPresentes: number;
	    dossiers: store.Dossier[];
	    publication?: ged.PublicationActe;
	    historique: store.EntreeJournal[];
	
	    static createFrom(source: any = {}) {
	        return new Fiche(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.acte = this.convertValues(source["acte"], store.Acte);
	        this.categorie = source["categorie"];
	        this.seance = this.convertValues(source["seance"], store.Seance);
	        this.etablissement = source["etablissement"];
	        this.details = source["details"];
	        this.documents = this.convertValues(source["documents"], DocumentFiche);
	        this.pjPresentes = source["pjPresentes"];
	        this.dossiers = this.convertValues(source["dossiers"], store.Dossier);
	        this.publication = this.convertValues(source["publication"], ged.PublicationActe);
	        this.historique = this.convertValues(source["historique"], store.EntreeJournal);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LotOCR {
	    base: number;
	    documents: DocumentOCR[];
	
	    static createFrom(source: any = {}) {
	        return new LotOCR(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.base = source["base"];
	        this.documents = this.convertValues(source["documents"], DocumentOCR);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NouveauSignataire {
	    nom: string;
	    fonction: string;
	    image: string;
	    valideDu: string;
	    valideAu: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new NouveauSignataire(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nom = source["nom"];
	        this.fonction = source["fonction"];
	        this.image = source["image"];
	        this.valideDu = source["valideDu"];
	        this.valideAu = source["valideAu"];
	        this.type = source["type"];
	    }
	}
	export class NouvelleVersion {
	    version: string;
	    adresse: string;
	
	    static createFrom(source: any = {}) {
	        return new NouvelleVersion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.adresse = source["adresse"];
	    }
	}
	export class Sauvegarde {
	    nom: string;
	    date: string;
	    taille: number;
	
	    static createFrom(source: any = {}) {
	        return new Sauvegarde(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nom = source["nom"];
	        this.date = source["date"];
	        this.taille = source["taille"];
	    }
	}
	export class TableauDeBord {
	    total: number;
	    pjManquantes: number;
	    aVenir: number;
	    pjEnAttente: number;
	    aVerser: number;
	    annees: string[];
	    derniereSauvegarde: string;
	    anomalies: number;
	
	    static createFrom(source: any = {}) {
	        return new TableauDeBord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.pjManquantes = source["pjManquantes"];
	        this.aVenir = source["aVenir"];
	        this.pjEnAttente = source["pjEnAttente"];
	        this.aVerser = source["aVerser"];
	        this.annees = source["annees"];
	        this.derniereSauvegarde = source["derniereSauvegarde"];
	        this.anomalies = source["anomalies"];
	    }
	}

}

export namespace classement {
	
	export class Modele {
	    objet: string;
	    defaut: string;
	    lireDeliberation: boolean;
	    possibles: string[];
	
	    static createFrom(source: any = {}) {
	        return new Modele(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.objet = source["objet"];
	        this.defaut = source["defaut"];
	        this.lireDeliberation = source["lireDeliberation"];
	        this.possibles = source["possibles"];
	    }
	}
	export class Regle {
	    categorie: string;
	    motsCles: string[];
	
	    static createFrom(source: any = {}) {
	        return new Regle(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categorie = source["categorie"];
	        this.motsCles = source["motsCles"];
	    }
	}
	export class Config {
	    categories: string[];
	    regles: Regle[];
	    generiques: Modele[];
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categories = source["categories"];
	        this.regles = this.convertValues(source["regles"], Regle);
	        this.generiques = this.convertValues(source["generiques"], Modele);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class Resultat {
	    categorie: string;
	    raison: string;
	
	    static createFrom(source: any = {}) {
	        return new Resultat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categorie = source["categorie"];
	        this.raison = source["raison"];
	    }
	}

}

export namespace ged {
	
	export class ActeACompleter {
	    id: number;
	    numero: string;
	    annee: string;
	    objet: string;
	    titre: string;
	    manquantes: number;
	    score: number;
	    motsCommuns: string[];
	    categorie: string;
	    raisons: string[];
	    autreCategorie: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ActeACompleter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.numero = source["numero"];
	        this.annee = source["annee"];
	        this.objet = source["objet"];
	        this.titre = source["titre"];
	        this.manquantes = source["manquantes"];
	        this.score = source["score"];
	        this.motsCommuns = source["motsCommuns"];
	        this.categorie = source["categorie"];
	        this.raisons = source["raisons"];
	        this.autreCategorie = source["autreCategorie"];
	    }
	}
	export class Anomalie {
	    type: string;
	    documentId: number;
	    acteId: number;
	    acte: string;
	    libelle: string;
	    chemin: string;
	    nouveauChemin: string;
	    signe: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Anomalie(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.documentId = source["documentId"];
	        this.acteId = source["acteId"];
	        this.acte = source["acte"];
	        this.libelle = source["libelle"];
	        this.chemin = source["chemin"];
	        this.nouveauChemin = source["nouveauChemin"];
	        this.signe = source["signe"];
	    }
	}
	export class ChangeStatut {
	    actes: number[];
	    statut: string;
	    date: string;
	    mode: string;
	    calculer: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChangeStatut(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actes = source["actes"];
	        this.statut = source["statut"];
	        this.date = source["date"];
	        this.mode = source["mode"];
	        this.calculer = source["calculer"];
	    }
	}
	export class Demande {
	    chemin: string;
	    categorie: string;
	    pieceJointe: boolean;
	    acte: string;
	
	    static createFrom(source: any = {}) {
	        return new Demande(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chemin = source["chemin"];
	        this.categorie = source["categorie"];
	        this.pieceJointe = source["pieceJointe"];
	        this.acte = source["acte"];
	    }
	}
	export class LigneAbsente {
	    annee: string;
	    numero: string;
	    objet: string;
	    etat: string;
	
	    static createFrom(source: any = {}) {
	        return new LigneAbsente(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.annee = source["annee"];
	        this.numero = source["numero"];
	        this.objet = source["objet"];
	        this.etat = source["etat"];
	    }
	}
	export class ManifesteSauvegarde {
	    format: number;
	    date: string;
	    version: string;
	    actes: number;
	    documents: number;
	    etablissements: store.Etablissement[];
	    schema: number;
	    aConvertir: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ManifesteSauvegarde(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.format = source["format"];
	        this.date = source["date"];
	        this.version = source["version"];
	        this.actes = source["actes"];
	        this.documents = source["documents"];
	        this.etablissements = this.convertValues(source["etablissements"], store.Etablissement);
	        this.schema = source["schema"];
	        this.aConvertir = source["aConvertir"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PieceEnAttente {
	    document: store.Document;
	    nom: string;
	    texte: string;
	    propositions: ActeACompleter[];
	
	    static createFrom(source: any = {}) {
	        return new PieceEnAttente(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.document = this.convertValues(source["document"], store.Document);
	        this.nom = source["nom"];
	        this.texte = source["texte"];
	        this.propositions = this.convertValues(source["propositions"], ActeACompleter);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PublicationActe {
	    active: boolean;
	    publie: boolean;
	    raison: string;
	    dossier: string;
	    combine: boolean;
	    combineRaison: string;
	
	    static createFrom(source: any = {}) {
	        return new PublicationActe(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.active = source["active"];
	        this.publie = source["publie"];
	        this.raison = source["raison"];
	        this.dossier = source["dossier"];
	        this.combine = source["combine"];
	        this.combineRaison = source["combineRaison"];
	    }
	}
	export class RapportExport {
	    lignes: number;
	    misAJour: number;
	    absents: LigneAbsente[];
	    ambigus: number;
	    sansSuite: number;
	
	    static createFrom(source: any = {}) {
	        return new RapportExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lignes = source["lignes"];
	        this.misAJour = source["misAJour"];
	        this.absents = this.convertValues(source["absents"], LigneAbsente);
	        this.ambigus = source["ambigus"];
	        this.sansSuite = source["sansSuite"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RapportImport {
	    actes: number;
	    ignores: number;
	    documents: number;
	    dossiers: number;
	    problemes: string[];
	
	    static createFrom(source: any = {}) {
	        return new RapportImport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actes = source["actes"];
	        this.ignores = source["ignores"];
	        this.documents = source["documents"];
	        this.dossiers = source["dossiers"];
	        this.problemes = source["problemes"];
	    }
	}
	export class RapportIntegrite {
	    date: string;
	    complet: boolean;
	    fichiers: number;
	    duree: string;
	    anomalies: Anomalie[];
	
	    static createFrom(source: any = {}) {
	        return new RapportIntegrite(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.complet = source["complet"];
	        this.fichiers = source["fichiers"];
	        this.duree = source["duree"];
	        this.anomalies = this.convertValues(source["anomalies"], Anomalie);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RapportPublication {
	    uai: string;
	    dossier: string;
	    date: string;
	    actes: number;
	    fichiers: number;
	    ajoutes: number;
	    misAJour: number;
	    retires: number;
	    problemes: string[];
	
	    static createFrom(source: any = {}) {
	        return new RapportPublication(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uai = source["uai"];
	        this.dossier = source["dossier"];
	        this.date = source["date"];
	        this.actes = source["actes"];
	        this.fichiers = source["fichiers"];
	        this.ajoutes = source["ajoutes"];
	        this.misAJour = source["misAJour"];
	        this.retires = source["retires"];
	        this.problemes = source["problemes"];
	    }
	}
	export class Reclassement {
	    acteId: number;
	    numero: string;
	    annee: string;
	    titre: string;
	    actuelle: string;
	    proposee: string;
	    raison: string;
	
	    static createFrom(source: any = {}) {
	        return new Reclassement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.acteId = source["acteId"];
	        this.numero = source["numero"];
	        this.annee = source["annee"];
	        this.titre = source["titre"];
	        this.actuelle = source["actuelle"];
	        this.proposee = source["proposee"];
	        this.raison = source["raison"];
	    }
	}
	export class Resultat {
	    chemin: string;
	    statut: string;
	    message: string;
	    acteId: number;
	
	    static createFrom(source: any = {}) {
	        return new Resultat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chemin = source["chemin"];
	        this.statut = source["statut"];
	        this.message = source["message"];
	        this.acteId = source["acteId"];
	    }
	}

}

export namespace store {
	
	export class Acte {
	    id: number;
	    uai: string;
	    annee: string;
	    numero: string;
	    emetteur: string;
	    transmissible: boolean;
	    objet: string;
	    seanceId: number;
	    remplace: string;
	    pjAttendues: number;
	    deliberation: string;
	    details: string;
	    categorieId: number;
	    statut: string;
	    afficheLe: string;
	    afficheMode: string;
	    afficheCalcul: string;
	    notes: string;
	    dossier: string;
	    etatDemact: string;
	    verseLe: string;
	    publierNotifie: boolean;
	    pjIndisponible: boolean;
	    archiveLe: string;
	    archiveMotif: string;
	    creeLe: string;
	    modifieLe: string;
	
	    static createFrom(source: any = {}) {
	        return new Acte(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uai = source["uai"];
	        this.annee = source["annee"];
	        this.numero = source["numero"];
	        this.emetteur = source["emetteur"];
	        this.transmissible = source["transmissible"];
	        this.objet = source["objet"];
	        this.seanceId = source["seanceId"];
	        this.remplace = source["remplace"];
	        this.pjAttendues = source["pjAttendues"];
	        this.deliberation = source["deliberation"];
	        this.details = source["details"];
	        this.categorieId = source["categorieId"];
	        this.statut = source["statut"];
	        this.afficheLe = source["afficheLe"];
	        this.afficheMode = source["afficheMode"];
	        this.afficheCalcul = source["afficheCalcul"];
	        this.notes = source["notes"];
	        this.dossier = source["dossier"];
	        this.etatDemact = source["etatDemact"];
	        this.verseLe = source["verseLe"];
	        this.publierNotifie = source["publierNotifie"];
	        this.pjIndisponible = source["pjIndisponible"];
	        this.archiveLe = source["archiveLe"];
	        this.archiveMotif = source["archiveMotif"];
	        this.creeLe = source["creeLe"];
	        this.modifieLe = source["modifieLe"];
	    }
	}
	export class ActeResume {
	    id: number;
	    uai: string;
	    annee: string;
	    numero: string;
	    emetteur: string;
	    transmissible: boolean;
	    objet: string;
	    categorie: string;
	    statut: string;
	    seanceNumero: number;
	    seanceDate: string;
	    pjAttendues: number;
	    pjPresentes: number;
	    pjIndisponible: boolean;
	    archiveLe: string;
	    aSonPdf: boolean;
	    nbSuivi: number;
	    remplace: string;
	    afficheLe: string;
	    titre: string;
	
	    static createFrom(source: any = {}) {
	        return new ActeResume(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uai = source["uai"];
	        this.annee = source["annee"];
	        this.numero = source["numero"];
	        this.emetteur = source["emetteur"];
	        this.transmissible = source["transmissible"];
	        this.objet = source["objet"];
	        this.categorie = source["categorie"];
	        this.statut = source["statut"];
	        this.seanceNumero = source["seanceNumero"];
	        this.seanceDate = source["seanceDate"];
	        this.pjAttendues = source["pjAttendues"];
	        this.pjPresentes = source["pjPresentes"];
	        this.pjIndisponible = source["pjIndisponible"];
	        this.archiveLe = source["archiveLe"];
	        this.aSonPdf = source["aSonPdf"];
	        this.nbSuivi = source["nbSuivi"];
	        this.remplace = source["remplace"];
	        this.afficheLe = source["afficheLe"];
	        this.titre = source["titre"];
	    }
	}
	export class Categorie {
	    id: number;
	    nom: string;
	    ordre: number;
	
	    static createFrom(source: any = {}) {
	        return new Categorie(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.ordre = source["ordre"];
	    }
	}
	export class Conversion {
	    de: number;
	    vers: number;
	    copie: string;
	
	    static createFrom(source: any = {}) {
	        return new Conversion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.de = source["de"];
	        this.vers = source["vers"];
	        this.copie = source["copie"];
	    }
	}
	export class Document {
	    id: number;
	    acteId: number;
	    seanceId: number;
	    ref: string;
	    role: string;
	    libelle: string;
	    ordre: number;
	    chemin: string;
	    nomOrigine: string;
	    sha256: string;
	    taille: number;
	    fichierModifieLe: string;
	    details: string;
	    importeLe: string;
	    publique: boolean;
	    lie: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Document(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.acteId = source["acteId"];
	        this.seanceId = source["seanceId"];
	        this.ref = source["ref"];
	        this.role = source["role"];
	        this.libelle = source["libelle"];
	        this.ordre = source["ordre"];
	        this.chemin = source["chemin"];
	        this.nomOrigine = source["nomOrigine"];
	        this.sha256 = source["sha256"];
	        this.taille = source["taille"];
	        this.fichierModifieLe = source["fichierModifieLe"];
	        this.details = source["details"];
	        this.importeLe = source["importeLe"];
	        this.publique = source["publique"];
	        this.lie = source["lie"];
	    }
	}
	export class Dossier {
	    id: number;
	    nom: string;
	    description: string;
	    nbActes: number;
	
	    static createFrom(source: any = {}) {
	        return new Dossier(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.description = source["description"];
	        this.nbActes = source["nbActes"];
	    }
	}
	export class ElementCorbeille {
	    id: number;
	    acteId: number;
	    libelle: string;
	    cheminOrigine: string;
	    cheminCorbeille: string;
	    supprimeLe: string;
	    acte: string;
	
	    static createFrom(source: any = {}) {
	        return new ElementCorbeille(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.acteId = source["acteId"];
	        this.libelle = source["libelle"];
	        this.cheminOrigine = source["cheminOrigine"];
	        this.cheminCorbeille = source["cheminCorbeille"];
	        this.supprimeLe = source["supprimeLe"];
	        this.acte = source["acte"];
	    }
	}
	export class EntreeJournal {
	    quand: string;
	    action: string;
	    details: string;
	
	    static createFrom(source: any = {}) {
	        return new EntreeJournal(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.quand = source["quand"];
	        this.action = source["action"];
	        this.details = source["details"];
	    }
	}
	export class Etablissement {
	    uai: string;
	    nom: string;
	    academie: string;
	    adresse: string;
	    dossierPublic: string;
	    lienPublic: string;
	
	    static createFrom(source: any = {}) {
	        return new Etablissement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uai = source["uai"];
	        this.nom = source["nom"];
	        this.academie = source["academie"];
	        this.adresse = source["adresse"];
	        this.dossierPublic = source["dossierPublic"];
	        this.lienPublic = source["lienPublic"];
	    }
	}
	export class FiltreActes {
	    annee: string;
	    categorieId: number;
	    statut: string;
	    texte: string;
	    pjManquantes: boolean;
	    seanceId: number;
	    dossierId: number;
	    aVerser: boolean;
	    archives: string;
	
	    static createFrom(source: any = {}) {
	        return new FiltreActes(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.annee = source["annee"];
	        this.categorieId = source["categorieId"];
	        this.statut = source["statut"];
	        this.texte = source["texte"];
	        this.pjManquantes = source["pjManquantes"];
	        this.seanceId = source["seanceId"];
	        this.dossierId = source["dossierId"];
	        this.aVerser = source["aVerser"];
	        this.archives = source["archives"];
	    }
	}
	export class Seance {
	    id: number;
	    uai: string;
	    annee: string;
	    emetteur: string;
	    numero: number;
	    reunieLe: string;
	    convoqueeLe: string;
	    presidence: string;
	
	    static createFrom(source: any = {}) {
	        return new Seance(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uai = source["uai"];
	        this.annee = source["annee"];
	        this.emetteur = source["emetteur"];
	        this.numero = source["numero"];
	        this.reunieLe = source["reunieLe"];
	        this.convoqueeLe = source["convoqueeLe"];
	        this.presidence = source["presidence"];
	    }
	}
	export class SeanceResume {
	    id: number;
	    uai: string;
	    annee: string;
	    emetteur: string;
	    numero: number;
	    reunieLe: string;
	    convoqueeLe: string;
	    presidence: string;
	    nbActes: number;
	    pvId: number;
	
	    static createFrom(source: any = {}) {
	        return new SeanceResume(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.uai = source["uai"];
	        this.annee = source["annee"];
	        this.emetteur = source["emetteur"];
	        this.numero = source["numero"];
	        this.reunieLe = source["reunieLe"];
	        this.convoqueeLe = source["convoqueeLe"];
	        this.presidence = source["presidence"];
	        this.nbActes = source["nbActes"];
	        this.pvId = source["pvId"];
	    }
	}
	export class Signataire {
	    id: number;
	    nom: string;
	    fonction: string;
	    fichier: string;
	    uai: string;
	    acteDelegationId: number;
	    valideDu: string;
	    valideAu: string;
	    creeLe: string;
	    type: string;
	
	    static createFrom(source: any = {}) {
	        return new Signataire(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.nom = source["nom"];
	        this.fonction = source["fonction"];
	        this.fichier = source["fichier"];
	        this.uai = source["uai"];
	        this.acteDelegationId = source["acteDelegationId"];
	        this.valideDu = source["valideDu"];
	        this.valideAu = source["valideAu"];
	        this.creeLe = source["creeLe"];
	        this.type = source["type"];
	    }
	}

}

