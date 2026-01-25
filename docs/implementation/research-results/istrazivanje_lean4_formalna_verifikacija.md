# Formalna verifikacija i proof sistemi (fokus: Lean 4)

*Datum: 2026-01-24 (Europe/Belgrade)*

Ovaj dokument je akademski pregled izbora proof asistenta, pitanja soundness/TCB, i automatizacije dokaza — sa fokusom na **Lean 4**, ali uz sistematsko poređenje sa **Coq (Rocq)**, **Isabelle/HOL**, **Agda**, **Idris 2**, i **SMT/Z3**. Cilj je da se dobije *argumentovana* slika: šta Lean 4 čini dobrim izborom, gde su realne slabosti, i koje “inženjerske politike” smanjuju rizike i povećavaju auditabilnost.

---

## 0. Sažetak (TL;DR)

- **Lean 4** je naročito jak kada su prioriteti: *metaprogramiranje, DSL-ovi, brzina i ergonomija*, i kada želite da **automatizaciju i “glue tooling” pišete u istom jeziku** kao i formalizaciju. Lean 4 je “fully extensible” (parser/elaborator/taktike/pretty printer/codegen) i ima **higijenski macro sistem** dizajniran za ITP-je.
- **Coq** ostaje zlatni standard za *zrelost*, ekosistem u verifikaciji softvera, i klasičan tok “specifikacija → dokaz → extraction”. Ima snažnu tradiciju “small kernel + untrusted tactics” (de Bruijn kriterijum) i dodatne mehanizme kao `coqchk` za nezavisno proveravanje `.vo` fajlova.
- **Isabelle/HOL** je najpraktičniji kada želite **jaku automatizaciju** (Sledgehammer, integracija sa ATP/SMT) i radite u **HOL** (klasična logika, manje ekspresivna od dependent types, ali često “lakša” za automation i industrijske case-ove). Sledgehammer se oslanja na LCF ethos: eksterni proveravači se *ne veruju*, nego se dokazi rekonstrušu u Isabelle-u.
- **Agda** i **Idris 2** su odlični za **dependently typed programming** i istraživanja tip teorije; tipično imaju slabiji “industrial verification” ekosistem u poređenju sa Coq/Isabelle/Lean+mathlib. Agda ima ugrađenu refleksiju; Idris ima elaborator reflection (tradicionalno: Idris 1), a u Idris 2 ekosistemu postoje biblioteke/tutorijali za metaprogramiranje.
- **SMT (Z3 i SMT-LIB)** daje ogromnu dobit na decidable fragmentima (bit-vektori, linearna aritmetika, arrays, UF). Ključna razlika nije samo “moć”, nego i **trustedness**: da li integracija vraća **checkable proof term/certificate** ili “samo kaže SAT/UNSAT”.

---

## 1. Terminologija: kernel, elaborator, TCB i de Bruijn kriterijum

- **Kernel** (u LCF/de Bruijn smislu) je mali deo sistema koji *konačno* proverava da je dokaz ispravan.
- **Elaborator** prevodi “lep” korisnički kod (implicitni argumenti, overloading, typeclass, notacije) u eksplicitne kernel termine.
- **TCB (Trusted Computing Base)** je skup komponenti koje morate da verujete da biste verovali rezultatu. Za “čist dokaz” TCB je prvenstveno kernel; za “verovanje izvršnom programu” (kompajliranom iz Lean/Coq/Isabelle-a) u TCB ulaze i compiler/runtime/codegen.

---

# 2. Formalna verifikacija i proof sistemi

## 2.1 Izbor proof asistenta i kernel-a

### 2.1.1 Zašto Lean 4 umesto Coq / Isabelle / Agda / Idris 2?

**Glavne akademske teze za Lean 4:**

1) **Ekstenzibilnost do nivoa jezika (metaprogramiranje kao “prva klasa”)**  
Lean 4 je dizajniran da korisnici mogu proširivati parser, elaborator, taktike, decision procedures, pretty printer i code generator u Lean-u (tj. bez “plugin” ekosistema u niskonivou jeziku). Ovo je suštinski argument u korist Lean 4 kad želite DSL-ove i duboke jezičke ekstenzije.

2) **Higijenski macro sistem za DSL**  
Lean 4 macro sistem je automatski higijenski: izbegava “capture” identifikatora kroz macro scope-ove. Ovo je veliki inženjerski plus za pouzdane DSL ekstenzije (manje “magičnih” bugova u notacijama).

3) **Performanse i inženjerska ergonomija**  
Lean 4 je pravljen da bude brži i pogodniji za velike biblioteke (npr. mathlib4). Performanse su važan faktor kada imate veliki broj fajlova/lemmi, CI, i timski rad.

4) **Ecosystem: mathlib4**  
Ako vaš domen dodiruje “klasičnu matematiku” ili generičke algebraic/analysis konstrukcije, mathlib je ogromna prednost. U praksi, dostupnost lemmi i struktura često dominira nad “čistom” teorijskom prednošću jezgra.

**Zašto neko ipak bira druge sisteme?**
- **Coq**: Tradicionalno najbolji za “program verification pipeline” i extraction, kao i ogromna baza literature i case studies (CompCert, VST, Fiat-Crypto…).  
- **Isabelle/HOL**: Najbolja “out-of-the-box” automatizacija + Sledgehammer stil; HOL je često lakše automatizovati i integrisati sa industrijskim tokovima.  
- **Agda**: Istraživanja tip teorije i dependently typed programming, veoma prirodno za konstruktivnu matematiku; jaka refleksija.  
- **Idris 2**: Fokus na dependently typed programiranje, praktične jezgrene osobine (totality, interaktivno programiranje), i elaborator reflection stil metaprogramiranja.

---

### 2.1.2 Kako dependent types utiču na encoding specifikacija?

**Dependent types** omogućavaju da se specifikacija “ugradi” u tipove. Dve ključne posledice:

- **Preciznije specifikacije**: npr. `Vec α n` (vektor dužine `n`) garantuje dimenziju u samom tipu, pa mnoge greške postaju nemoguće.
- **Dokazi kao programi**: formalna verifikacija postaje “kompoziciona” — dokaz o jednoj komponenti se ponovo koristi kao deo veće specifikacije.

**Trošak**:  
- **Teže type checking/elaboration** i više “meta” problema (unifikacija, inference, typeclass search).
- Ponekad **slabija automatizacija** nego u HOL-u (ali Lean/Coq pokušavaju da to nadomeste taktikama, refleksijom, i integracijom sa SMT/ATP).

---

### 2.1.3 Da li je CIC optimalan fundament?

Lean i Coq su u porodici sistema zasnovanih na **(ekstenzijama) Calculus of Inductive Constructions (CIC)** / zavisnoj tip teoriji sa induktivnim tipovima.

**Prednosti CIC (u odnosu na HOL):**
- Jedinstveni jezik za programe i dokaze.
- Induktivni tipovi i zavisna eliminacija direktno podržavaju “specifikacije kao tipove”.

**Mane/trade-off:**
- Kernel/type checker je konceptualno složeniji.
- Ekstenzije (quotients, extensionality axioms) mogu narušiti “computational behavior” (npr. evaluacija zatvorenih `Nat` termina može stati ako se oslanja na određene aksiome).

**Kada HOL (Isabelle/HOL) može biti “bolji fundament”?**
- Ako su vam ciljevi uglavnom u domenu first-order/typed HOL i želite maksimalnu automatizaciju (Sledgehammer + SMT/ATP).
- Ako je dependent typing “overkill” i povećava složenost elaboracije bez dovoljno koristi.

Zaključak: “optimalnost” je uslovna — zavisi od toga da li vam treba ekspresivnost dependent types i koliko vrednujete automation i jednostavnost logike.

---

### 2.1.4 Prednosti/mane Lean-ovog macro sistema za DSL

**Prednosti:**
- **Higijena** (automatsko izbegavanje capture-a) čini DSL ekstenzije stabilnijim.
- **Macros + Elaborators**: makroi su “Syntax → Syntax”, dok elaboratori mogu direktno interpretirati novu sintaksu kao i ugrađene konstrukcije.
- **Uniformnost**: isti jezik (Lean) za proveravanje + metaprogramiranje.

**Mane:**
- DSL-ovi mogu povećati “magičnost” projekta: lakše je napraviti nešto moćno, ali i teže auditovati ako nema discipline (npr. mnogo custom elaboratora).
- Stabilnost DSL-a može zavisiti od detalja elaboracije i internog API-ja koji evoluira.

**Pragmatična preporuka:**
- Za DSL-ove koji su kritični za audit: preferirati *male, eksplicitne makroe* i izbegavati “previše pametne” elaboratore osim kad je jasno opravdano.

---

### 2.1.5 Kako mathlib utiče na proof reuse i performanse?

**Proof reuse**:
- Mathlib obezbeđuje ogromnu bazu definicija, struktura, lemma, i taktika; time drastično smanjuje “reinventing the wheel”.
- Tip-klase i hijerarhije struktura omogućavaju da teoreme stated za apstraktne strukture rade za mnoge konkretne instance.

**Performanse i toolchain**:
- Mathlib4 se u praksi koristi sa prekompajliranim `.olean` artefaktima (Lake cache), što značajno ubrzava start projekta i CI.
- Ali “brzina” zavisi od discipline: nekontrolisana typeclass pretraga, simp lemma eksplozija i agresivne taktike mogu usporiti elaboraciju.

---

### 2.1.6 Komparativna tabela (sa fokusom na tvoje teme)

| Sistem | Osnova (logika) | Stil arhitekture | Automatizacija | Metaprogramiranje / DSL | Ekosistem (reuse) | Code/extraction |
|---|---|---|---|---|---|---|
| **Lean 4** | Dependent type theory (CIC-ish + quotients, ext.) | mali kernel + elaborator/taktike | `simp`, `aesop`, `linarith`, ekosistem taktika; rastući SMT | higijenski makroi + elaboratori; metaprogramiranje u Lean-u | **mathlib4** (veliko) | Lean kao PL; “trust compiled code” širi TCB |
| **Coq (Rocq)** | CIC | mali kernel (de Bruijn kriterijum) | moćan Ltac, ssreflect, hammeri | plugin/taktike, MetaCoq | ogromna verifikaciona literatura | extraction (OCaml/Haskell/Scheme), erasure |
| **Isabelle/HOL** | HOL (klasična logika) | LCF kernel | **Sledgehammer**, auto, nitpick, quickcheck | Isar + ML; codegen | AFP + industrijski case-ovi (seL4) | codegen (SML/OCaml/Haskell/Scala) |
| **Agda** | Martin-Löf TT (konstruktivno) | kernel + termination checker | manje “hammer” automatizacije | refleksija (quote/unquote) | stdlib, ali manji “industrial verif” | programiranje + ekstrakcije/compilation (ograničeno) |
| **Idris 2** | Dependent types (TT-ish) | compiler-oriented | ograničenije proof tooling | elaborator reflection ekosistem | manja proof baza | compiled language (fokus na programiranje) |
| **SMT/Z3** | Decidable fragments FOL + teorije | solver | full automation u fragmentima | API/SMT-LIB | masovno korišćeno u verifikaciji | ne daje “proof” osim uz certifikate/reconstruction |

---

### 2.1.7 Primeri iz literature i repozitorijuma (za “benchmark intuiciju”)

**Lean 4**
- `mathlib4` (glavna biblioteka): https://github.com/leanprover-community/mathlib4  
- `Aesop` (white-box proof search): https://github.com/leanprover-community/aesop  
- `Lean4Lean` (drugi checker/kernel u Lean-u): https://github.com/digama0/lean4lean  
- `Lean-SMT` (SMT integracija sa rekonstrukcijom): https://github.com/ufmg-smite/lean-smt  
  - Paper: https://arxiv.org/abs/2505.15796  

**Coq**
- CompCert (verified C compiler): https://compcert.org/  
- Verified Software Toolchain (VST): https://vst.cs.princeton.edu/  
- Fiat-Crypto: https://github.com/mit-plv/fiat-crypto  

**Isabelle/HOL**
- seL4 verifikacija (Isabelle/HOL): https://sel4.systems/  
- AFP (Archive of Formal Proofs): https://www.isa-afp.org/

---

## 2.2 Soundness i trusted computing base

### 2.2.1 Koliki je TCB Lean 4 kernel-a?

U “proof assistant” smislu, Lean 4 je klasičan: **kernel je mali type checker** za core tip teoriju. Ključna napomena: kernel ne radi elaboraciju (unifikaciju/implicitne argumente) i ne radi termination checking kao zaseban modul; to se rešava elaboracijom u primitive recursors.

**Zašto je ovo važno?**  
- Greške u elaboratoru obično ne mogu proizvesti lažan dokaz *ako kernel proverava eksplicitni term* (LCF/de Bruijn filozofija).  
- Ali elaborator može proizvesti “drugačiji term nego što je korisnik mislio” (problem “what did I actually prove?”), što je više problem *auditabilnosti* nego soundness.

**Širi TCB kada kompajliraš/izvršavaš kod:**  
Ako veruješ izvršnom programu dobijenom kompajliranjem Lean koda, moraš verovati i Lean compiler/runtime-u, što je odvojeno od kernela.

---

### 2.2.2 Kako verifikovati sam kernel (self-verification problem)?

Postoje tri dominantna pristupa:

1) **N-verzija proveravača (differential checking)**  
Imati *dve* implementacije kernela/checkera i proveravati iste artefakte u oba.  
- Lean4Lean je upravo u ovom pravcu: “external checker” za Lean 4 napisan u Lean-u (može da proveri i **mathlib**; tipično je ~20–50% sporiji od referentnog C++ checkera). **Napomena:** projekat je u velikoj meri deriviran iz C++ kernela, pa nije potpuno nezavisna implementacija (moguće deljenje nekih bugova), ali i dalje daje dodatni sloj poverenja (druga implementacija, drugačiji ekosistem i mogućnost da se o njemu formalno dokazuju svojstva).

2) **Formalizacija metateorije i dokaz korektnosti checkera**  
Najambicioznije: formalizovati tip teoriju i dokazati da checker ispravno implementira pravila.  
- Coq ekosistem ima MetaCoq (certified meta-programming/metatheory).  
- Lean4Lean eksplicitno cilja sličnu ideju za Lean.

3) **Proof export i independent re-verification**  
Izvoz proof termina u format koji proverava nezavisni minimalni proveravač (ili drugi proverivač u drugom jeziku).

**Praktično:**
- U kratkom roku, (1) je najrealniji i najviše smanjuje rizik od implementacionih bugova.
- (2) je dugoročna strategija za maksimalno poverenje.

---

### 2.2.3 Da li su Lean-ovi axiomi (propext, funext, Quot) bezbedni?

Lean standardna biblioteka uvodi:
- **propositional extensionality (`propext`)**,
- **quotient konstrukciju (`Quot`)** (sa axiomom `quot.sound`), koja dalje implicira **function extensionality (`funext`)**.

Akademski gledano, ovi dodaci su standardni za rad u klasičnoj matematici i modelabilni su u klasičnim set-teorijskim semantikama; međutim, pragmatično bitno je:

- Korišćenje ovih aksioma može **blokirati evaluaciju** (kernel više ne može da “izračuna” neke zatvorene termine kao numerale), što je relevantno za *computational extraction* i dokazno-programerske scenarije.

**Preporuka za use-case gde je računanje bitno (npr. extraction, certified computation):**
- Minimalizovati aksiome; pratiti koje aksiome theorem koristi (Lean ima komandnu podršku da prikaže aksiome zavisnosti).

---

### 2.2.4 Kako tretirati potential bugs u type checker-u?

Realističan “inženjerski” pristup (bez tvrdnje da je savršen):

- **Pinuj toolchain** (Lean verzija + mathlib commit) i izbegavaj “rolling update” bez CI provere.
- U CI dodaj **drugu proveru**: npr. Lean4Lean ili drugi checker (kad je primenljivo), ili bar `lean4checker` za detekciju “environment hacking”.
- Redovno radi “clean rebuild” u izolovanom okruženju (reproducible builds) da smanjiš rizik od cache/artefakt problema.
- U kritičnim projektima, razmotri “2 proveravača + 2 mašine” kao “cheap” mitigaciju.

---

### 2.2.5 Da li treba independent re-verification (proof export)?

**Ako ti je cilj visok nivo poverenja** (npr. safety/security critical), odgovor je: *da, idealno*.

Najpraktičniji koraci u Lean 4 ekosistemu danas:
- **Lean4Lean** kao alternativni checker (dodatni sloj).
- Eksport/rekonstrukcija dokaza u slučaju SMT/ATP integracija (slično Sledgehammer filozofiji: ne veruješ solveru, nego verifikuješ rekonstruisan dokaz).

---

## 2.3 Proof automation i taktički jezik

### 2.3.1 Balans: čitljivost vs automatizacija

Dve ekstremne strategije su loše:
- “Sve ručno”: auditabilno, ali skupo i sporo.
- “Sve hammer”: brzo, ali često krhko i teško za održavanje.

U praksi se koristi **stratifikacija automatizacije**:
1) *Lokalna, deterministička simplifikacija* (`simp only`, `dsimp`, `simp (config := ...)`)
2) *Mala refleksiona/aritmetička automatizacija* (`linarith`, `omega`/`nlinarith` gde ima smisla)
3) *Search* (`aesop`) uz auditabilne izlaze (`aesop?`)
4) *SMT backend* za decidable fragmente, idealno sa rekonstrukcijom u Lean dokaz.

---

### 2.3.2 Koje taktike dozvoliti da očuvamo auditabilnost?

Predlog “policy”-ja (podesivo po projektu):

**Dozvoljeno (default):**
- `simp` ali *samo ako zatvara cilj* ili ako se odmah sledi sa `simp?` → `simp only [...]` refaktorom.
- `simp only [...]` (preferirano)
- `dsimp`, `cases`, `induction`, `constructor`, `aesop?` (preferirano u odnosu na `aesop`)
- `linarith` u domenima gde je očekivano stabilan (linear arithmetic)
- “small” custom lemmas i lokalni rewrite-i

**Oprezno / uz review:**
- `aesop` (bez `?`) ako ne ostavlja jasan trag; bolja praksa je `aesop?` i zamena predlogom.
- agresivni globalni `[simp]` atributi na “velikim” lemma skupovima
- “hammer” integracije bez rekonstrukcije

---

### 2.3.3 Kako ograničiti `simp` da bude deterministička i stabilna?

Problemi sa `simp` najčešće nisu “nedeterminističnost u runtime-u”, nego **krhkost**: promena biblioteke dodaje novu `[simp]` lemu i promeni rezultat.

**Praktične tehnike:**
- `simp?` → Lean predloži tačan set lemma; zatim ručno prepiši u `simp only [..]`.
- Koristi `simp (config := { maxSteps := ..., maxDischargeDepth := ... })` da ograničiš eksploziju i povećaš predvidljivost.
- Izbegavaj `simp` kao “partial step” (tj. `simp` koji ne zatvara cilj) jer takvi dokazi lako postanu krhki.

---

### 2.3.4 Da li je `aesop` previše “black box”?

`aesop` je dizajniran kao **white-box proof search**: pravila su eksplicitna, pretraga je vođena heuristikama, a postoji i podrška za *izvoz dokaza*.

Ključna auditabilna praksa:
- koristiti **`aesop?`** koji ispiše pronađeni dokaz kao “Try this” predlog, i onda *zamrznuti* dokaz u skriptu (ili minimalizovati).

---

### 2.3.5 Kako meriti “kvalitet” dokaza?

Ne postoji univerzalna metrika, ali u praksi rade sledeće:

**Stabilnost (najvažnije):**
- Koliko često dokaz puca pri update mathlib/Lean?
- Da li zavisi od globalnih `[simp]` lemma ili od eksplicitnih lista?

**Čitljivost/auditabilnost:**
- Broj “skokova” (dugi `by` blokovi bez strukture).
- Da li je dokaz “lokalan” (koristi nekoliko relevantnih lemma) ili “globalni search”?

**Reuse:**
- Da li lemma ima dobru generalnost (tip-klase, polimorfizam) ili je previše specifična?

**Performanse:**
- Vreme elaboracije, broj elaboration koraka, i CI stabilnost.

---

### 2.3.6 Kada koristiti SMT backend umesto nativnih taktika?

SMT je odličan za:
- linearna aritmetika (LIA), bitvektori, arrays + select/store, equality + UF
- trivijalne “glue” obaveze u verifikaciji programa (invarianti, pre/post uslovi)

**Ali**: integracija mora biti pažljivo izabrana.

- Ako SMT integracija **rekonstruiše dokaz u Lean** (ili daje proverljiv sertifikat), onda kernel ostaje “finalni arbitar” i ne morate verovati solveru za soundness.
- Ako integracija samo pozove solver i prihvati “SAT/UNSAT”, onda SMT solver ulazi u TCB.

U Isabelle svetu, Sledgehammer je istorijski primer dizajna koji *ne veruje* eksternom proveravaču: cilj je da se dobije Isabelle dokaz u izvornoj formi.

---

# 3. Preporučeni “research checklist” za projekat koji već koristi Lean 4

1) **Definiši režim aksioma**  
- Da li dozvoljavate `propext/Quot` i klasične aksiome?  
- Da li zahtevate “computational” dokaze bez aksioma?

2) **Taktike i audit trail**  
- Uvedi pravilo: `simp` ne sme da ostane “u sred” dokaza → preferiraj `simp?`/`simp only`.  
- `aesop?` umesto `aesop` u kritičnim delovima.

3) **TCB mitigacije**  
- Pinuj verzije (toolchain + mathlib).  
- Dodaj “second checker” kad god je moguće (Lean4Lean) ili bar “environment replay” alat.

4) **SMT**  
- Koristi SMT samo uz rekonstrukciju ili proverljive sertifikate, gde je moguće.

---

# 4. Bibliografija i ključni izvori (selektivno)

## Lean 4 (osnove, kernel, axiomi, makroi)
- *The Lean 4 Theorem Prover and Programming Language* (de Moura & Ullrich), PDF: https://lean-lang.org/papers/lean4.pdf  
- Lean Reference Manual (Elaboration & Compilation): https://lean-lang.org/doc/reference/latest/Elaboration-and-Compilation/  
- Lean Reference Manual (Macros + hygiene): https://lean-lang.org/doc/reference/latest/Notations-and-Macros/Macros/  
- *Axioms and Computation* (Theorem Proving in Lean 4): https://lean-lang.org/theorem_proving_in_lean4/Axioms-and-Computation/  
- *Hygienic Macro Expansion for Theorem Proving Languages* (Ullrich): https://pp.ipd.kit.edu/uploads/publikationen/ullrich20beyond.pdf  

## Lean 4: dodatni checker i TCB
- *Lean4Lean: Towards a Verified Typechecker for Lean, in Lean* (Carneiro), arXiv: https://arxiv.org/abs/2403.14064  
- Lean4Lean repo: https://github.com/digama0/lean4lean  
- *Type Checking in Lean 4* (ammkrn): https://ammkrn.github.io/type_checking_in_lean4/  

## mathlib
- *The Lean Mathematical Library* (mathlib paper), PDF: https://leanprover-community.github.io/papers/mathlib-paper.pdf  
- mathlib4 repo: https://github.com/leanprover-community/mathlib4  

## Automatizacija u Lean 4
- Aesop paper: https://people.compute.dtu.dk/ahfrom/aesop-camera-ready.pdf  
- Aesop repo: https://github.com/leanprover-community/aesop  
- Simp doc (Lean community): https://leanprover-community.github.io/extras/simp.html  
- Lean-SMT paper (SMT proof reconstruction u Lean): https://arxiv.org/abs/2505.15796  
- Lean-SMT repo: https://github.com/ufmg-smite/lean-smt  

## Coq (Rocq)
- Coq/Rocq Reference Manual (kernel/de Bruijn criterion): https://rocq-prover.org/doc/V8.15.1/refman/language/core/index.html  
- Coq extraction docs: https://rocq-prover.org/doc/v8.11/refman/addendum/extraction.html  
- MetaCoq: https://sozeau.gitlabpages.inria.fr/www/research/publications/drafts/The_MetaCoq_Project.pdf  
- `coqchk` (standalone checker) mention: https://rocq-prover.org/doc/V8.8.2/refman/credits.html  

## Isabelle/HOL
- Sledgehammer (PAAR paper): https://www.cl.cam.ac.uk/~lp15/papers/Automation/paar.pdf  
- Sledgehammer “history/tips” (Paulson): https://lawrencecpaulson.github.io/2022/04/13/Sledgehammer.html  
- *From LCF to Isabelle/HOL* (Paulson): https://arxiv.org/pdf/1907.02836  
- Isabelle codegen tutorial: https://isabelle.in.tum.de/doc/codegen.pdf  

## SMT/Z3
- Z3 paper (de Moura & Bjørner): https://algos.inesc-id.pt/projects/timewarp/ref13.pdf  
- SMT-LIB standard (v2.0): https://smt-lib.org/papers/smt-lib-reference-v2.0-r10.12.21.pdf  

## Industrijski “case studies” (komparativno)
- seL4 (Isabelle/HOL): https://www.sigops.org/s/conferences/sosp/2009/papers/klein-sosp09.pdf  
- CompCert (Coq): https://dl.acm.org/doi/10.1145/1538788.1538814  

---

## 5. Napomena o opsegu

Ovaj dokument je namerno “fokusiran”: cilja teme iz tvoje strukture (2.1–2.3). Ako želiš nastavak (npr. *metodologija razvoja specifikacija*, *organizacija repozitorijuma*, *konvencije dokazivanja*, *CI pipeline za Lean 4*, *style guide za mathlib-like projekte*), to može biti sledeće poglavlje.

