# Illustrations météo

- [Aperçu de l'ensemble](apercu.png)
- [Bannière de montagnes et forêt](banner-mountains.png) — 2178 × 424 px, PNG transparent.
- [64 pictogrammes météo](weather/) — 320 × 320 px chacun, encre noire et transparence alpha.
- [72 pictogrammes d'interface](ui/) — onglets, catégories et commandes, [aperçu d'origine](apercu-ui.png), [catalogue](ui/README.md).

Les pictogrammes sont centrés sur une surface carrée avec des marges transparentes. Ils sont conçus pour être redimensionnés et superposés sur les PNG du tableau de bord e-ink. Les noms en anglais correspondent aux identifiants utilisés par le projet.

## Conditions météo Open-Meteo

Chaque code météo publié par Open-Meteo possède une illustration correspondante.

| Code WMO | Condition | Fichier dans `weather/` |
| --- | --- | --- |
| 0 | Ciel dégagé | `sun.png` |
| 1 | Généralement ensoleillé | `mostly_sunny.png` |
| 2 | Partiellement nuageux | `partly.png` |
| 3 | Ciel couvert | `overcast.png` |
| 45 | Brouillard | `fog.png` |
| 48 | Brouillard givrant | `freezing_fog.png` |
| 51 | Bruine faible | `drizzle_light.png` |
| 53 | Bruine modérée | `drizzle.png` |
| 55 | Bruine dense | `drizzle_heavy.png` |
| 56 | Bruine verglaçante faible | `freezing_drizzle_light.png` |
| 57 | Bruine verglaçante dense | `freezing_drizzle_heavy.png` |
| 61 | Pluie faible | `rain_light.png` |
| 63 | Pluie modérée | `rain.png` |
| 65 | Pluie forte | `rain_heavy.png` |
| 66 | Pluie verglaçante faible | `freezing_rain_light.png` |
| 67 | Pluie verglaçante forte | `freezing_rain_heavy.png` |
| 71 | Neige faible | `snow_light.png` |
| 73 | Neige modérée | `snow.png` |
| 75 | Neige forte | `snow_heavy.png` |
| 77 | Neige en grains | `snow_grains.png` |
| 80 | Averses de pluie faibles | `rain_shower_light.png` |
| 81 | Averses de pluie modérées | `rain_shower.png` |
| 82 | Averses de pluie très fortes | `rain_shower_heavy.png` |
| 85 | Averses de neige faibles | `snow_shower_light.png` |
| 86 | Averses de neige fortes | `snow_shower_heavy.png` |
| 95 | Orage | `storm.png` |
| 96 | Orage avec grêle faible | `storm_hail_light.png` |
| 97 | Orage violent | `storm_heavy.png` |
| 99 | Orage avec grêle forte | `storm_hail_heavy.png` |

[Documentation des codes météo Open-Meteo](https://open-meteo.com/en/docs#weather_variable_documentation).

## Conditions nocturnes

| Condition | Fichier |
| --- | --- |
| Nuit claire | `night_clear.png` |
| Nuit généralement dégagée | `night_mostly_clear.png` |
| Nuit partiellement nuageuse | `night_partly.png` |
| Brouillard nocturne | `night_fog.png` |
| Pluie nocturne | `night_rain.png` |
| Neige nocturne | `night_snow.png` |
| Orage nocturne | `night_storm.png` |

## Autres phénomènes

| Condition | Fichier |
| --- | --- |
| Nuage | `cloud.png` |
| Goutte de pluie | `raindrop.png` |
| Pluie et neige mêlées | `sleet.png` |
| Grêle | `hail.png` |
| Brume sèche | `haze.png` |
| Fumée | `smoke.png` |
| Tempête de poussière | `dust_storm.png` |
| Blizzard | `blizzard.png` |
| Gel et givre | `frost.png` |
| Glace et verglas | `ice.png` |
| Tornade | `tornado.png` |
| Ouragan | `hurricane.png` |

## Mesures et indicateurs

| Indicateur | Fichier |
| --- | --- |
| Vent | `wind.png` |
| Rafales de vent | `wind_gusts.png` |
| Direction du vent | `wind_direction.png` |
| Humidité relative | `humidity.png` |
| Lever du soleil | `sunrise.png` |
| Coucher du soleil | `sunset.png` |
| Température | `temperature.png` |
| Température ressentie | `feels_like.png` |
| Température maximale | `temperature_high.png` |
| Température minimale | `temperature_low.png` |
| Pression atmosphérique | `pressure.png` |
| Visibilité | `visibility.png` |
| Indice UV | `uv_index.png` |
| Probabilité de précipitations | `precipitation_chance.png` |
| Accumulation de neige | `snow_accumulation.png` |
| Qualité de l'air | `air_quality.png` |

## Génération

Illustrations créées avec l'outil ImageGen intégré. Les consignes de génération étaient les suivantes.

- Bannière panoramique de montagnes canadiennes et de conifères, en gravure à l'encre noire inspirée des journaux anciens, sans texte et sur fond transparent.
- Planche de 16 pictogrammes pour le ciel, les nuages, les conditions nocturnes, le brouillard et la pluie. Traits noirs arrondis, formes sobres, grille de 4 × 4 et séparation transparente.
- Planche de 16 pictogrammes pour les précipitations hivernales, la neige, la grêle et les orages, assortie à la première planche.
- Planche de 16 pictogrammes pour les indicateurs météo, notamment le vent, les températures, l'humidité, les levers et couchers du soleil.
- Planche de 16 pictogrammes supplémentaires pour les variantes nocturnes et les conditions plus rares, dont le blizzard, la fumée et les tempêtes.

Les planches ont été découpées en PNG individuels et centrées sur une toile transparente. L'encre et les niveaux d'opacité ont été contrôlés.
