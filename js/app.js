const API = "/api/anime";

/* TRADUCTIONS */

const translations = {
    fr:{
        search:"Rechercher",placeholder:"Rechercher un anime...",
        subtitle:"Explore tes animes préférés et découvre leurs univers.",
        loading:"Chargement...",calculating:"Calcul du total...",
        found:"animes trouvés",noAnime:"Aucun anime trouvé.",
        error:"Impossible de charger les animes.",
        totalEpisodes:"Épisodes au total",totalSeasons:"Saisons TV",
        totalMovies:"Films officiels",score:"Note",date:"Date de sortie",
        genres:"Genres",noScore:"Non noté",unknown:"Inconnu",
        noGenres:"Non renseigné",synopsis:"Résumé non disponible en français.",
        seasonChoice:"Choisir une saison ou un film",
        noSeasons:"Aucune saison ou aucun film officiel référencé.",
        tv:"Saison TV",movie:"Film",
        followed:"🔥 Les plus suivis",
        favorites:"❤️ Les plus ajoutés aux favoris",
        longest:"⏳ Les animes les plus longs",
        topRated:"🏆 Les mieux notés de tous les temps",
        current:"📈 Les plus populaires actuellement",
        loadingProfile:"Chargement du profil...",
        loadingSeasons:"Recherche des saisons et des films...",
        seasonError:"Impossible de récupérer les saisons.",
        favoriteAdd:"Ajouter aux favoris",
        favoriteRemove:"Retirer des favoris",
        myFavorites:"❤️ Mes favoris",
        favoritesEmpty:"Aucun favori pour le moment. Ajoutez-en avec le cœur sur une carte.",
        favoritesLimit:"Vous pouvez enregistrer jusqu’à 10 favoris.",
        favoriteAdded:"Ajouté aux favoris.",
        favoriteRemoved:"Retiré des favoris.",
        favoritesLoadError:"Impossible de charger les favoris enregistrés.",
        favoritesSaveError:"Impossible d’enregistrer ce favori.",
        genreNames:{
            Adventure:"Aventure",Comedy:"Comédie",Drama:"Drame",Ecchi:"Ecchi",
            Fantasy:"Fantastique",Harem:"Harem",Hentai:"Hentai",Horror:"Horreur",
            Josei:"Josei",Kids:"Enfants",Magic:"Magie",
            "Martial Arts":"Arts martiaux",Mecha:"Mecha",Military:"Militaire",
            Music:"Musique",Mystery:"Mystère",Parody:"Parodie",Police:"Police",
            Psychological:"Psychologique",Romance:"Romance",Samurai:"Samouraï",
            School:"École","Sci-Fi":"Science-fiction",Seinen:"Seinen",
            Shoujo:"Shōjo",Shounen:"Shōnen","Slice of Life":"Tranche de vie",
            Space:"Espace",Sports:"Sports","Super Power":"Super-pouvoirs",
            Supernatural:"Surnaturel",Thriller:"Thriller",Vampire:"Vampire",
            Yaoi:"Yaoi",Yuri:"Yuri"
        }
    },
    en:{
        search:"Search",placeholder:"Search for an anime...",
        subtitle:"Explore your favorite anime and discover their worlds.",
        loading:"Loading...",calculating:"Calculating total...",
        found:"anime found",noAnime:"No anime found.",
        error:"Unable to load anime.",
        totalEpisodes:"Total episodes",totalSeasons:"TV seasons",
        totalMovies:"Official movies",score:"Rating",
        date:"Release date",genres:"Genres",
        noScore:"Not rated",unknown:"Unknown",
        noGenres:"Not available",synopsis:"No synopsis available.",
        seasonChoice:"Choose a season or movie",
        noSeasons:"No official seasons or movies referenced.",
        tv:"TV season",movie:"Movie",
        followed:"🔥 Most followed",favorites:"❤️ Most favorited",
        longest:"⏳ Longest anime",
        topRated:"🏆 Highest rated of all time",
        current:"📈 Currently popular",
        loadingProfile:"Loading profile...",
        loadingSeasons:"Searching for seasons and movies...",
        seasonError:"Unable to retrieve seasons.",
        favoriteAdd:"Add to favorites",
        favoriteRemove:"Remove from favorites",
        myFavorites:"❤️ My favorites",
        favoritesEmpty:"No favorites yet. Add one with the heart on an anime card.",
        favoritesLimit:"You can save up to 10 favorites.",
        favoriteAdded:"Added to favorites.",
        favoriteRemoved:"Removed from favorites.",
        favoritesLoadError:"Unable to load saved favorites.",
        favoritesSaveError:"Unable to save this favorite."
    }
};

const pageParameters = new URLSearchParams(window.location.search);
const requestedLanguage = pageParameters.get("lang");
let currentLanguage = Object.prototype.hasOwnProperty.call(translations,requestedLanguage)
    ? requestedLanguage
    : "fr";
let lastSearch = pageParameters.get("q") || "";
let currentRequest = 0;
let profileRequest = 0;

const categoryCache = new Map();
const animeResponseCache = new Map();
const franchiseStatsCache = new Map();
const franchiseStatsPending = new Map();
const MAX_FAVORITES = 10;

let favoritesLoadFailed = false;
let favorites = [];

async function loadFavorites(){
    try{
        const response = await fetch("/api/favorites");
        if(!response.ok) throw new Error("API_ERROR");

        const loadedFavorites = await response.json();
        if(!Array.isArray(loadedFavorites)) throw new Error("Favoris enregistrés invalides.");

        favorites = loadedFavorites
            .filter(anime=>anime && anime.id && anime.attributes)
            .slice(0,MAX_FAVORITES);
    }catch(error){
        favoritesLoadFailed = true;
        console.error("Erreur de chargement des favoris :",error);
    }

    const showEmpty = document.getElementById("homeSections").style.display!=="none";
    renderFavoritesSection(showEmpty);
}

function getText(){
    return translations[currentLanguage];
}

function getGenres(anime){
    if(!anime.genres) return getText().noGenres;

    return anime.genres.split(", ").map(genre=>
        getText().genreNames?.[genre] || genre
    ).join(", ");
}

function getSynopsis(anime){
    const attributes = anime.attributes || {};
    const synopsis = attributes.synopsis;

    if(currentLanguage==="fr"){
        if(synopsis && typeof synopsis==="object" && synopsis.fr) return synopsis.fr;
        if(attributes.synopsisFr || attributes.synopsis_fr){
            return attributes.synopsisFr || attributes.synopsis_fr;
        }
        return getText().synopsis;
    }

    if(synopsis && typeof synopsis==="object"){
        return synopsis.en || attributes.synopsisEn || attributes.synopsis_en || getText().synopsis;
    }

    return synopsis || getText().synopsis;
}

function getTitle(anime){
    const a = anime.attributes || {};

    return a.titles?.[currentLanguage] ||
        a.titles?.en ||
        a.canonicalTitle ||
        a.titles?.en_jp ||
        getText().unknown;
}

function getDate(anime){
    const date = anime.attributes?.startDate;
    if(!date) return getText().unknown;

    const locales = {fr:"fr-FR",en:"en-GB"};

    return new Date(date).toLocaleDateString(locales[currentLanguage]);
}

function formatNumber(number){
    const locales = {fr:"fr-FR",en:"en-GB"};

    return Number(number).toLocaleString(locales[currentLanguage]);
}

function favoriteRecord(anime){
    const attributes = anime.attributes || {};

    return {
        id:String(anime.id),
        attributes:{
            titles:attributes.titles || {},
            canonicalTitle:attributes.canonicalTitle || "",
            posterImage:attributes.posterImage || {}
        }
    };
}

function isFavorite(animeId){
    return favorites.some(anime=>String(anime.id)===String(animeId));
}

function updateFavoriteButton(button,animeId){
    const favorite = isFavorite(animeId);
    const label = favorite ? getText().favoriteRemove : getText().favoriteAdd;

    button.dataset.animeId = String(animeId);
    button.textContent = favorite ? "♥" : "♡";
    button.setAttribute("aria-label",label);
    button.setAttribute("title",label);
    button.setAttribute("aria-pressed",String(favorite));
}

function createFavoriteButton(anime){
    const button = document.createElement("button");
    button.type = "button";
    button.className = "favorite-button";

    button.addEventListener("click",event=>{
        event.stopPropagation();
        toggleFavorite(anime);
    });

    updateFavoriteButton(button,anime.id);
    return button;
}

async function saveFavorites(nextFavorites){
    const response = await fetch("/api/favorites",{
        method:"PUT",
        headers:{"Content-Type":"application/json"},
        body:JSON.stringify(nextFavorites)
    });
    if(!response.ok) throw new Error("API_ERROR");

    const savedFavorites = await response.json();
    if(!Array.isArray(savedFavorites)) throw new Error("Favoris enregistrés invalides.");

    favorites = savedFavorites;
    favoritesLoadFailed = false;
}

function renderFavoritesSection(showEmpty=false){
    const section = document.getElementById("favoritesSection");
    const row = document.getElementById("favoritesRow");
    const status = document.getElementById("favoritesStatus");

    section.hidden = favorites.length===0 && !showEmpty;
    if(section.hidden) return;

    document.getElementById("favoritesHeading").textContent =
        getText().myFavorites+" ("+favorites.length+"/"+MAX_FAVORITES+")";
    row.innerHTML = "";
    status.textContent = favoritesLoadFailed ? getText().favoritesLoadError : "";

    if(favorites.length===0){
        row.textContent = getText().favoritesEmpty;
        return;
    }

    favorites.forEach(anime=>row.appendChild(createAnimeCard(anime)));
}

let favoriteUpdates = Promise.resolve();

function toggleFavorite(anime){
    favoriteUpdates = favoriteUpdates.then(async()=>{
        const id = String(anime.id);
        const existingIndex = favorites.findIndex(item=>String(item.id)===id);
        let nextFavorites;

        if(existingIndex>=0){
            nextFavorites = favorites.filter(item=>String(item.id)!==id);
        }else{
            if(favorites.length>=MAX_FAVORITES){
                document.getElementById("favoritesStatus").textContent = getText().favoritesLimit;
                return;
            }

            nextFavorites = [...favorites,favoriteRecord(anime)];
        }

        try{
            await saveFavorites(nextFavorites);
        }catch(error){
            favoritesLoadFailed = true;
            console.error("Erreur d’enregistrement des favoris :",error);
            document.getElementById("favoritesStatus").textContent = getText().favoritesSaveError;
            return;
        }

        const showEmpty = document.getElementById("homeSections").style.display!=="none";
        renderFavoritesSection(showEmpty);

        document.getElementById("favoritesStatus").textContent =
            existingIndex>=0 ? getText().favoriteRemoved : getText().favoriteAdded;

        document.querySelectorAll(".favorite-button").forEach(button=>
            updateFavoriteButton(button,button.dataset.animeId)
        );
    });

    favoriteUpdates = favoriteUpdates.catch(error=>{
        console.error("Erreur inattendue des favoris :",error);
        document.getElementById("favoritesStatus").textContent = getText().favoritesSaveError;
    });
}

const categories = [
    {id:"followed",sort:"-userCount"},
    {id:"favorites",sort:"-favoritesCount"},
    {id:"longest",sort:"-episodeCount"},
    {id:"topRated",sort:"-averageRating"},
    {id:"current",sort:"-userCount",status:"current"}
];

/* RELATIONS */

function normalizeRole(role){
    return String(role || "")
        .toLowerCase()
        .replace(/[^a-z]/g,"");
}

function getRelatedIds(anime,included=[]){
    const ids = new Set();
    const relationRefs = anime.relationships?.mediaRelationships?.data || [];
    const relationMap = new Map();
    const animeMap = new Map();

    included.forEach(item=>{
        if(item.type==="mediaRelationships"){
            relationMap.set(String(item.id),item);
        }

        if(item.type==="anime"){
            animeMap.set(String(item.id),item);
        }
    });

    relationRefs.forEach(ref=>{
        const relation = relationMap.get(String(ref.id));
        if(!relation) return;

        const role = normalizeRole(relation.attributes?.role);
        const source = relation.relationships?.source?.data;
        const destination = relation.relationships?.destination?.data;

        let target = null;

        if(source?.type==="anime" && String(source.id)!==String(anime.id)){
            target = source;
        }

        if(destination?.type==="anime" && String(destination.id)!==String(anime.id)){
            target = destination;
        }

        if(!target) return;

        const targetAnime = animeMap.get(String(target.id));
        const subtype = String(targetAnime?.attributes?.subtype || "").toLowerCase();

        const isPrequelOrSequel = role==="prequel" || role==="sequel";
        const isRelatedMovie = role==="sidestory" && subtype==="movie";

        if(isPrequelOrSequel || isRelatedMovie){
            ids.add(String(target.id));
        }
    });

    return ids;
}

/* REGROUPEMENT */

function groupAnimes(animeList,included=[]){
    const animeMap = new Map();

    animeList.forEach(anime=>animeMap.set(String(anime.id),anime));

    const parent = new Map();

    function find(id){
        if(!parent.has(id)) parent.set(id,id);
        if(parent.get(id)!==id) parent.set(id,find(parent.get(id)));
        return parent.get(id);
    }

    function unite(id1,id2){
        const root1 = find(id1);
        const root2 = find(id2);
        if(root1!==root2) parent.set(root2,root1);
    }

    animeList.forEach(anime=>{
        const relatedIds = getRelatedIds(anime,included);

        relatedIds.forEach(id=>{
            if(animeMap.has(id)) unite(String(anime.id),id);
        });
    });

    const groups = new Map();

    animeList.forEach(anime=>{
        const root = find(String(anime.id));
        if(!groups.has(root)) groups.set(root,[]);
        groups.get(root).push(anime);
    });

    return Array.from(groups.values()).map(items=>{
        items.sort((a,b)=>{
            const dateA = a.attributes?.startDate || "9999";
            const dateB = b.attributes?.startDate || "9999";
            return dateA.localeCompare(dateB);
        });

        return {main:items[0],items:items};
    });
}

/* RÉCUPÉRATION DES RELATIONS */

async function fetchAnimeRelations(id){
    const key = String(id);

    if(animeResponseCache.has(key)){
        return animeResponseCache.get(key);
    }

    const request = (async()=>{
        const params = new URLSearchParams({
            include:"mediaRelationships,mediaRelationships.destination,mediaRelationships.source"
        });

        const response = await fetch(API+"/"+key+"?"+params.toString());

        if(!response.ok) throw new Error("Anime introuvable : "+key);

        return await response.json();
    })();

    animeResponseCache.set(key,request);

    try{
        return await request;
    }catch(error){
        animeResponseCache.delete(key);
        throw error;
    }
}

/* RÉCUPÉRATION DE LA FRANCHISE */

async function getFranchiseAnime(startAnime,requestId=null){
    const found = new Map();
    const visited = new Set();
    let queue = [String(startAnime.id)];

    found.set(String(startAnime.id),startAnime);

    const batchSize = 4;

    while(queue.length>0){
        if(requestId!==null && requestId!==profileRequest) return [];

        const batch = queue.filter(id=>!visited.has(id)).slice(0,batchSize);
        queue = queue.filter(id=>!batch.includes(id));

        if(batch.length===0) break;

        batch.forEach(id=>visited.add(id));

        const results = await Promise.allSettled(
            batch.map(id=>fetchAnimeRelations(id))
        );

        if(requestId!==null && requestId!==profileRequest) return [];

        results.forEach(result=>{
            if(result.status!=="fulfilled") return;

            const data = result.value;
            if(!data.data) return;

            const anime = data.data;
            found.set(String(anime.id),anime);

            const included = data.included || [];
            const relatedIds = getRelatedIds(anime,included);

            relatedIds.forEach(id=>{
                if(!visited.has(id) && !queue.includes(id)) queue.push(id);
            });

            included.forEach(item=>{
                if(item.type==="anime" && relatedIds.has(String(item.id))){
                    found.set(String(item.id),item);
                }
            });
        });
    }

    return Array.from(found.values()).sort((a,b)=>{
        const dateA = a.attributes?.startDate || "9999";
        const dateB = b.attributes?.startDate || "9999";
        return dateA.localeCompare(dateB);
    });
}

/* FILTRAGE DES SAISONS ET FILMS */

function getTvSeasons(franchise){
    return franchise.filter(anime=>
        String(anime.attributes?.subtype || "").toLowerCase()==="tv"
    );
}

function getOfficialMovies(franchise){
    return franchise.filter(anime=>
        String(anime.attributes?.subtype || "").toLowerCase()==="movie"
    );
}

function getOfficialEntries(franchise){
    return franchise.filter(anime=>{
        const subtype = String(anime.attributes?.subtype || "").toLowerCase();
        return subtype==="tv" || subtype==="movie";
    });
}

/* STATISTIQUES */

async function getFranchiseStats(anime){
    const id = String(anime.id);

    if(franchiseStatsCache.has(id)) return franchiseStatsCache.get(id);
    if(franchiseStatsPending.has(id)) return franchiseStatsPending.get(id);

    const promise = (async()=>{
        const franchise = await getFranchiseAnime(anime);
        const tvSeasons = getTvSeasons(franchise);
        const movies = getOfficialMovies(franchise);

        const totalEpisodes = tvSeasons.reduce((total,item)=>{
            const count = Number(item.attributes?.episodeCount);
            return total+(Number.isFinite(count)&&count>0?count:0);
        },0);

        const stats = {
            totalEpisodes,
            totalSeasons:tvSeasons.length,
            totalMovies:movies.length,
            franchise
        };

        franchise.forEach(item=>{
            franchiseStatsCache.set(String(item.id),stats);
        });

        return stats;
    })();

    franchiseStatsPending.set(id,promise);

    try{
        return await promise;
    }finally{
        franchiseStatsPending.delete(id);
    }
}

/* MISE À JOUR DES CARTES */

async function updateCardTotal(card,anime,episodeElement){
    try{
        const stats = await getFranchiseStats(anime);
        if(!card.isConnected) return;

        episodeElement.textContent =
            getText().totalEpisodes+" : "+formatNumber(stats.totalEpisodes);

        const seasonsElement = card.querySelector(".total-seasons");
        const moviesElement = card.querySelector(".total-movies");

        if(seasonsElement){
            seasonsElement.textContent =
                getText().totalSeasons+" : "+stats.totalSeasons;
        }

        if(moviesElement){
            moviesElement.textContent =
                getText().totalMovies+" : "+stats.totalMovies;
        }
    }catch(error){
        console.error("Erreur calcul total :",error);

        if(card.isConnected){
            episodeElement.textContent =
                getText().totalEpisodes+" : "+getText().unknown;
        }
    }
}

/* OBSERVATEUR */

const cardObserver = "IntersectionObserver" in window
    ? new IntersectionObserver(entries=>{
        entries.forEach(entry=>{
            if(!entry.isIntersecting) return;

            const card = entry.target;
            cardObserver.unobserve(card);
            updateCardTotal(card,card._anime,card._episodeElement);
        });
    },{rootMargin:"400px"})
    : null;

function observeAnimeCard(card,anime,episodeElement){
    card._anime = anime;
    card._episodeElement = episodeElement;

    if(cardObserver) cardObserver.observe(card);
    else updateCardTotal(card,anime,episodeElement);
}

/* CARTES */

function createAnimeCard(anime,className="anime-item"){
    const a = anime.attributes || {};
    const card = document.createElement("div");
    card.className = className;

    const img = document.createElement("img");
    img.src = a.posterImage?.medium || a.posterImage?.small || "";
    img.alt = getTitle(anime);
    img.loading = "lazy";
    img.onerror = ()=>img.style.display="none";

    const title = document.createElement("h3");
    title.textContent = getTitle(anime);

    const episodes = document.createElement("p");
    episodes.className = "total-card";
    episodes.textContent = getText().totalEpisodes+" : "+getText().calculating;

    const seasons = document.createElement("p");
    seasons.className = "total-seasons";

    const movies = document.createElement("p");
    movies.className = "total-movies";

    card.append(img,title,episodes,seasons,movies,createFavoriteButton(anime));
    observeAnimeCard(card,anime,episodes);

    card.addEventListener("click",()=>openProfile(anime));

    return card;
}

/* CATÉGORIES */

async function loadCategory(category,force=false){
    if(!force && categoryCache.has(category.id)) return categoryCache.get(category.id);

    const params = new URLSearchParams({
        sort:category.sort,
        "page[limit]":"20",
        include:"mediaRelationships,mediaRelationships.destination,mediaRelationships.source"
    });

    if(category.status) params.set("filter[status]",category.status);

    const response = await fetch(API+"?"+params.toString());
    if(!response.ok) throw new Error("API_ERROR");

    const data = await response.json();
    const groups = groupAnimes(data.data||[],data.included||[]);
    const results = groups.slice(0,16);

    categoryCache.set(category.id,results);
    return results;
}

/* ACCUEIL */

async function loadHomeSections(force=false){
    const requestId = ++currentRequest;

    const home = document.getElementById("homeSections");
    const results = document.getElementById("animes");
    const message = document.getElementById("message");

    home.style.display = "flex";
    results.style.display = "none";
    message.textContent = "";
    home.innerHTML = "";
    renderFavoritesSection(true);

    for(let i=0;i<categories.length;i++){
        if(requestId!==currentRequest) return;

        const category = categories[i];
        const section = document.createElement("section");
        section.className = "anime-section";

        const header = document.createElement("div");
        header.className = "section-header";

        const heading = document.createElement("h2");
        heading.textContent = getText()[category.id];

        const arrows = document.createElement("div");
        arrows.className = "arrows";

        const row = document.createElement("div");
        row.className = "anime-row";

        const left = document.createElement("button");
        left.className = "arrow";
        left.textContent = "‹";

        const right = document.createElement("button");
        right.className = "arrow";
        right.textContent = "›";

        left.addEventListener("click",()=>row.scrollBy({left:-600,behavior:"smooth"}));
        right.addEventListener("click",()=>row.scrollBy({left:600,behavior:"smooth"}));

        arrows.append(left,right);
        header.append(heading,arrows);

        const loading = document.createElement("p");
        loading.className = "section-loading";
        loading.textContent = getText().loading;

        row.appendChild(loading);
        section.append(header,row);
        home.appendChild(section);

        try{
            const groups = await loadCategory(category,force);
            if(requestId!==currentRequest) return;

            row.innerHTML = "";

            if(groups.length===0) row.textContent = getText().noAnime;

            groups.forEach(group=>{
                const card = createAnimeCard(group.main);
                row.appendChild(card);
            });
        }catch(error){
            console.error(category.id,error);
            if(requestId!==currentRequest) return;
            row.textContent = getText().error;
        }

        if(i<categories.length-1){
            await new Promise(resolve=>setTimeout(resolve,300));
        }
    }
}

/* RECHERCHE */

async function getAnimes(search=""){
    lastSearch = search;
    const requestId = ++currentRequest;

    const container = document.getElementById("animes");
    const home = document.getElementById("homeSections");
    const message = document.getElementById("message");

    home.style.display = "none";
    container.style.display = "grid";
    container.innerHTML = "";
    renderFavoritesSection(false);
    message.textContent = getText().loading;

    try{
        const params = new URLSearchParams({
            "filter[text]":search,
            "page[limit]":"20",
            include:"genres,mediaRelationships,mediaRelationships.destination,mediaRelationships.source"
        });

        const response = await fetch(API+"?"+params.toString());
        if(!response.ok) throw new Error("API_ERROR");

        const data = await response.json();
        if(requestId!==currentRequest) return;

        const groups = groupAnimes(data.data||[],data.included||[]);

        if(groups.length===0){
            message.textContent = getText().noAnime;
            return;
        }

        message.textContent = groups.length+" "+getText().found;

        groups.slice(0,16).forEach(group=>{
            const anime = group.main;
            const card = document.createElement("div");
            card.className = "card";

            const img = document.createElement("img");
            img.src = anime.attributes?.posterImage?.medium || anime.attributes?.posterImage?.small || "";
            img.alt = getTitle(anime);
            img.loading = "lazy";
            img.onerror = ()=>img.style.display="none";

            const title = document.createElement("h2");
            title.textContent = getTitle(anime);

            const episodes = document.createElement("p");
            episodes.className = "total-card";
            episodes.textContent = getText().totalEpisodes+" : "+getText().calculating;

            const seasons = document.createElement("p");
            seasons.className = "total-seasons";

            const movies = document.createElement("p");
            movies.className = "total-movies";

            const date = document.createElement("p");
            date.textContent = getText().date+" : "+getDate(anime);

            card.append(img,title,episodes,seasons,movies,date,createFavoriteButton(anime));
            observeAnimeCard(card,anime,episodes);

            card.addEventListener("click",()=>openProfile(anime));
            container.appendChild(card);
        });
    }catch(error){
        if(requestId!==currentRequest) return;
        message.textContent = getText().error;
        console.error(error);
    }
}

/* STATISTIQUES */

function createStatBox(label,value){
    const box = document.createElement("div");
    box.className = "stat-box";

    const statLabel = document.createElement("span");
    statLabel.className = "stat-label";
    statLabel.textContent = label;

    const statValue = document.createElement("span");
    statValue.className = "stat-value";
    statValue.textContent = formatNumber(value);

    box.append(statLabel,statValue);
    return box;
}

/* PROFIL */

function renderSeasonProfile(anime,franchise){
    const profile = document.getElementById("profileContent");
    const a = anime.attributes || {};

    const tvSeasons = getTvSeasons(franchise);
    const movies = getOfficialMovies(franchise);

    const totalEpisodes = tvSeasons.reduce((total,item)=>{
        const count = Number(item.attributes?.episodeCount);
        return total+(Number.isFinite(count)&&count>0?count:0);
    },0);

    profile.innerHTML = "";

    const header = document.createElement("div");
    header.className = "profile-header";

    const img = document.createElement("img");
    img.src = a.posterImage?.large || a.posterImage?.medium || "";
    img.alt = getTitle(anime);
    img.onerror = ()=>img.style.display="none";

    const info = document.createElement("div");
    info.className = "profile-info";

    const title = document.createElement("h2");
    title.textContent = getTitle(anime);

    const stats = document.createElement("div");
    stats.className = "franchise-stats";

    stats.append(
        createStatBox(getText().totalEpisodes,totalEpisodes),
        createStatBox(getText().totalSeasons,tvSeasons.length),
        createStatBox(getText().totalMovies,movies.length)
    );

    const score = document.createElement("p");
    score.textContent = getText().score+" : "+(a.averageRating ?? getText().noScore);

    const date = document.createElement("p");
    date.textContent = getText().date+" : "+getDate(anime);

    const genre = document.createElement("p");
    genre.textContent = getText().genres+" : "+getGenres(anime);

    const description = document.createElement("p");
    description.textContent = getSynopsis(anime);

    info.append(title,stats,score,date,genre,description);
    header.append(img,info);
    profile.appendChild(header);
}

/* GENRES */

async function loadSeasonGenres(anime,requestId){
    try{
        const response = await fetch(API+"/"+anime.id+"?include=genres");
        if(!response.ok) return;

        const data = await response.json();
        if(requestId!==profileRequest) return;

        anime.genres = (data.included||[])
            .filter(item=>item.type==="genres")
            .map(item=>item.attributes?.name)
            .filter(Boolean)
            .join(", ");
    }catch(error){
        console.error("Erreur genres :",error);
    }
}

/* PROFIL ET SAISONS */

async function openProfile(anime){
    const requestId = ++profileRequest;

    const modal = document.getElementById("animeModal");
    const profile = document.getElementById("profileContent");
    const selector = document.getElementById("seasonSelect");
    const heading = document.getElementById("seasonHeading");
    const seasonMessage = document.getElementById("seasonMessage");

    modal.style.display = "block";
    profile.textContent = getText().loadingProfile;

    selector.innerHTML = "";
    selector.disabled = true;
    heading.textContent = getText().seasonChoice;
    seasonMessage.textContent = getText().loadingSeasons;

    try{
        const franchise = await getFranchiseAnime(anime,requestId);
        if(requestId!==profileRequest) return;

        const officialEntries = getOfficialEntries(franchise);
        selector.innerHTML = "";

        officialEntries.forEach(entry=>{
            const option = document.createElement("option");
            option.value = String(entry.id);

            const year = entry.attributes?.startDate?.substring(0,4) || getText().unknown;
            const subtype = String(entry.attributes?.subtype||"").toLowerCase();
            const typeLabel = subtype==="movie" ? getText().movie : getText().tv;

            option.textContent = getTitle(entry)+" ("+year+") - "+typeLabel;
            selector.appendChild(option);
        });

        selector.disabled = false;

        const tvSeasons = getTvSeasons(franchise);
        const movies = getOfficialMovies(franchise);

        seasonMessage.textContent =
            tvSeasons.length+" "+getText().totalSeasons.toLowerCase()+
            " • "+movies.length+" "+getText().totalMovies.toLowerCase();

        const initialSeason =
            officialEntries.find(item=>String(item.id)===String(anime.id)) ||
            tvSeasons[0] ||
            officialEntries[0];

        if(!initialSeason){
            profile.textContent = getText().noSeasons;
            selector.disabled = true;
            return;
        }

        selector.value = String(initialSeason.id);

        async function displaySeason(season){
            if(requestId!==profileRequest) return;

            profile.textContent = getText().loadingProfile;
            await loadSeasonGenres(season,requestId);

            if(requestId!==profileRequest) return;
            renderSeasonProfile(season,franchise);
        }

        await displaySeason(initialSeason);

        selector.onchange = async()=>{
            const selectedSeason = officialEntries.find(item=>String(item.id)===selector.value);
            if(selectedSeason) await displaySeason(selectedSeason);
        };
    }catch(error){
        if(requestId!==profileRequest) return;

        profile.textContent = getText().error;
        seasonMessage.textContent = getText().seasonError;
        console.error("Erreur profil :",error);
    }
}

/* FERMER LE PROFIL */

function closeProfile(){
    profileRequest++;
    document.getElementById("animeModal").style.display = "none";
}

document.getElementById("closeModal").addEventListener("click",closeProfile);

document.getElementById("animeModal").addEventListener("click",event=>{
    if(event.target.id==="animeModal") closeProfile();
});

/* RECHERCHE */

document.getElementById("searchForm").addEventListener("submit",event=>{
    event.preventDefault();

    const search = document.getElementById("searchInput").value.trim();

    if(search===""){
        lastSearch = "";
        loadHomeSections();
    }else{
        getAnimes(search);
    }
});

/* LANGUE */

document.documentElement.lang = currentLanguage;
document.getElementById("languageSelect").value = currentLanguage;
document.getElementById("subtitle").textContent = getText().subtitle;
document.getElementById("searchButton").textContent = getText().search;
document.getElementById("searchInput").placeholder = getText().placeholder;
document.getElementById("seasonHeading").textContent = getText().seasonChoice;
document.querySelector("#seasonSelect option").textContent = getText().loading;

if(lastSearch){
    document.getElementById("searchInput").value = lastSearch;
}

document.getElementById("languageSelect").addEventListener("change",()=>{
    const url = new URL(window.location.href);
    const selectedLanguage = document.getElementById("languageSelect").value;
    const search = document.getElementById("searchInput").value.trim();

    url.searchParams.set("lang",selectedLanguage);

    if(search){
        url.searchParams.set("q",search);
    }else{
        url.searchParams.delete("q");
    }

    window.location.assign(url.toString());
});

/* DÉMARRAGE */

loadFavorites();

if(lastSearch){
    getAnimes(lastSearch);
}else{
    loadHomeSections();
}