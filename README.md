# fun_list

## 1. Sprendžiamo uždavinio aprašymas

### 1.1. Sistemos paskirtis

**Projekto tikslas** – palengvinti režisierių ir jų filmų vertinimo procesą bei palengvinti šių įvertinimų peržiūrą ir saugojimą.

**Veikimo principas** – kuriamą platformą sudaro dvi dalys:

- **internetinė aplikacija**, kuria naudosis svečiai, nariai, moderatoriai ir administratorius;
- **REST sąsaja**.

Svečiai, aplankę internetinę platformą, turės galimybę peržiūrėti visus įvertinimus ir bendrą informaciją apie individualius filmus bei režisierius. Narys galės įvertinti filmą. Moderatorius turės galimybę pridėti naujus filmus ir režisierius, o administratorius turės papildomą leidimą valdyti vartotojus.

### 1.2. Funkciniai reikalavimai

Reikalavimai veikia hierarchijos principu – aukštesnė rolė gali daryti viską, ką gali žemesnės rolės.

```
Svečias → Narys → Moderatorius → Administratorius
```

#### Svečias (neregistruotas sistemos vartotojas)

1. Peržiūrėti saugomų filmų ir režisierių duomenis.
2. Peržiūrėti filmo komentarus.

#### Narys

1. Įvertinti filmą:
   1. Sukurti komentarą.
   2. Suteikti filmui reitingą.
2. Atnaujinti savo vertinimą.
3. Šalinti savo vertinimą.

#### Moderatorius

1. Pridėti / šalinti / redaguoti filmus.
2. Pridėti / šalinti / redaguoti režisierius.
3. Šalinti vertinimus.

#### Administratorius

1. Keisti narių rolę.
2. Šalinti narius.

## 2. Sistemos architektūra

Sistema yra paleidžiama panaudojus sistemos konteinerio atvaizdą.
```
ghcr.io/funke-a/fun_list:latest
```

![architektūra](assets/deployment_pog.svg)

## 3. Naudotojo sąsajos projektas

### pagrindinis puslapis

![home page wireframe](assets/frontend/wire/wire_home.png)
![home page result](assets/frontend/res/res_home.png)

### sarašų puslapis

![home page wireframe](assets/frontend/wire/wire_list.png)
![home page result](assets/frontend/res/res_list.png)

### formos puslapis

![home page wireframe](assets/frontend/wire/wire_form.png)
![home page result](assets/frontend/res/res_form.png)

## 4. Išvados

### 1. REST sąsaja

REST sąsajos/backend įgyvendinimui buvo naudota Go programavimo kalba. Go yra dažnai naudojama sistemų backend kūrimui tai kuriant sąsają nereikejo ieškoti daug papildomų nestandartinių bibliotekų. Programavimo metu geriau susipažinau su Go kalbos net biblioteka.

### 2. Naudotojo sąsaja

Naudotojo sąsajos įgyvendinimui buvo panaudotas javascript karkasas **Vue**. Su Vue yra patogu kurti mažesnius projektus nes karkasas turi *.vue failus kurie saugo individualaus sąsajos komponento js/html/css kodą. Darbo metu išmokau geriau dirbti su javascript ir Vue karkasu.

### 3. Sistemos talpinimas (hosting)

Tam, kad tinklapį būtu lengva publikuoti sukūriau konteinerio atvaizdą ir patalpinau ghcr platformoje. Proceso metu išmokau geriau dirbti su Containerfiles.
