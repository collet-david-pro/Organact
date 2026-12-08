export namespace app {
	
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
	    }
	}
	export class AppInfo {
	    version: string;
	    stockage: string;
	    erreur: string;
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.stockage = source["stockage"];
	        this.erreur = source["erreur"];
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
	        this.nom = source["nom"];
	        this.infos = source["infos"];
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
	    proposition?: ged.Proposition;
	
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
	        this.proposition = this.convertValues(source["proposition"], ged.Proposition);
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
	    aConfirmer: number;
	    aAfficher: number;
	    annees: string[];
	
	    static createFrom(source: any = {}) {
	        return new TableauDeBord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.pjManquantes = source["pjManquantes"];
	        this.aConfirmer = source["aConfirmer"];
	        this.aAfficher = source["aAfficher"];
	        this.annees = source["annees"];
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
	
	export class ChangeStatut {
	    actes: number[];
	    statut: string;
	    date: string;
	    mode: string;
	
	    static createFrom(source: any = {}) {
	        return new ChangeStatut(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actes = source["actes"];
	        this.statut = source["statut"];
	        this.date = source["date"];
	        this.mode = source["mode"];
	    }
	}
	export class Demande {
	    chemin: string;
	    categorie: string;
	
	    static createFrom(source: any = {}) {
	        return new Demande(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chemin = source["chemin"];
	        this.categorie = source["categorie"];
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
	export class Proposition {
	    statut: string;
	    raison: string;
	
	    static createFrom(source: any = {}) {
	        return new Proposition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statut = source["statut"];
	        this.raison = source["raison"];
	    }
	}
	export class RapportExport {
	    lignes: number;
	    misAJour: number;
	    absents: LigneAbsente[];
	    ambigus: number;
	
	    static createFrom(source: any = {}) {
	        return new RapportExport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lignes = source["lignes"];
	        this.misAJour = source["misAJour"];
	        this.absents = this.convertValues(source["absents"], LigneAbsente);
	        this.ambigus = source["ambigus"];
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
	    notes: string;
	    dossier: string;
	    etatDemact: string;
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
	        this.notes = source["notes"];
	        this.dossier = source["dossier"];
	        this.etatDemact = source["etatDemact"];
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
	    aSonPdf: boolean;
	    nbSuivi: number;
	    remplace: string;
	    afficheLe: string;
	    titre: string;
	    proposition: string;
	    propositionRaison: string;
	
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
	        this.aSonPdf = source["aSonPdf"];
	        this.nbSuivi = source["nbSuivi"];
	        this.remplace = source["remplace"];
	        this.afficheLe = source["afficheLe"];
	        this.titre = source["titre"];
	        this.proposition = source["proposition"];
	        this.propositionRaison = source["propositionRaison"];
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
	export class Etablissement {
	    uai: string;
	    nom: string;
	    academie: string;
	    adresse: string;
	
	    static createFrom(source: any = {}) {
	        return new Etablissement(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.uai = source["uai"];
	        this.nom = source["nom"];
	        this.academie = source["academie"];
	        this.adresse = source["adresse"];
	    }
	}
	export class FiltreActes {
	    annee: string;
	    categorieId: number;
	    statut: string;
	    texte: string;
	    pjManquantes: boolean;
	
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
	    }
	}

}

