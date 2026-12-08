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
	
	    static createFrom(source: any = {}) {
	        return new AppInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.stockage = source["stockage"];
	    }
	}

}

