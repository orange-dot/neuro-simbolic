# Istraživačke teme i otvoreni problemi

Pre početka implementacije neuro-simboličkog sistema za proof-driven self-improvement, neophodno je temeljno istražiti sledeće oblasti. Svaka tema sadrži postavljeni problem, istraživačka pitanja, i reference na postojeću literaturu.

---

## 1. Teorijski temelji i matematička ograničenja

### 1.1 Gödelova nekompletnost i limiti samoreferencije

**Problem:** Svaki dovoljno ekspresivan formalni sistem sadrži istinite tvrdnje koje nisu dokazive unutar tog sistema. Kako dizajnirati self-improvement petlju koja priznaje ove limite?

**Istraživačka pitanja:**
- Kako formalno karakterisati granice self-improvement-a u prisustvu Gödelovih ograničenja?
- Da li postoji hijerarhija meta-sistema koja omogućava parcijalnu samoreferenciju bez kontradikcija?
- Kako detektovati kada sistem pokušava dokazati nedokazivu tvrdnju (halting problem)?
- Koje klase transformacija su garantovano dokazive u ograničenim fragmentima logike?

**Relevantna literatura:**
- Gödel (1931): O formalno neodlučivim propozicijama
- Löb's theorem i self-reference u dokazima
- Ordinal analysis i proof-theoretic strength

### 1.2 Decidabilnost i kompleksnost dokaza

**Problem:** Proof search u opštim logikama je neodlučiv ili računski neizvodljiv. Potrebno je identifikovati tractable fragmente.

**Istraživačka pitanja:**
- Koji fragmenti logike prvog reda omogućavaju efikasan proof search?
- Kako se kompleksnost menja sa dodavanjem aritmetike, indukcije, ili tipova višeg reda?
- Da li postoje "sweet spots" između ekspresivnosti i decidabilnosti za naš use case?
- Kakva je veza između tipa dokaza i računske kompleksnosti verifikacije?

**Teorijska osnova:**
- Decidable fragments: monadic second-order logic, Presburger arithmetic
- Complexity of proof verification vs proof search
- Trade-offs u SAT/SMT solving

---

## 2. Formalna verifikacija i proof sistemi

### 2.1 Izbor proof asistenta i kernel-a

**Problem:** Lean 4 je izabran, ali postoje fundamentalna pitanja o njegovoj adekvatnosti.

**Istraživačka pitanja:**
- Zašto Lean 4 umesto Coq, Isabelle/HOL, Agda, ili Idris 2?
- Kako Lean-ov dependent type system utiče na encoding specifikacija?
- Da li je Calculus of Inductive Constructions (CIC) optimalan fundament?
- Koje su prednosti/mane Lean-ovog macro sistema za DSL?
- Kako mathlib utiče na proof reuse i performance?

**Komparativna analiza:**
- Lean 4: performanse, metaprogramiranje, dependent types
- Coq: zrelost, extraction, taktički jezik
- Isabelle: automation (sledgehammer), code generation
- Z3/SMT: decidable fragments, automatizacija

### 2.2 Soundness i trusted computing base

**Problem:** Ceo sistem zavisi od korektnosti proof kernel-a.

**Istraživačka pitanja:**
- Koliki je trusted computing base (TCB) Lean 4 kernel-a?
- Kako verifikovati sam kernel (self-verification problem)?
- Da li su Lean-ovi axiomi (propext, funext, Quot) bezbedni za naš use case?
- Kako tretirati potential bugs u type checker-u?
- Da li treba independent re-verification dokaza (proof export)?

### 2.3 Proof automation i taktički jezik

**Problem:** Balans između čitljivih dokaza i efikasne automatizacije.

**Istraživačka pitanja:**
- Koje taktike dozvoliti da očuvamo auditabilnost?
- Kako ograničiti `simp` da bude deterministička?
- Da li je `aesop` previše "black box" za naše potrebe?
- Kako meriti "kvalitet" dokaza (dužina, čitljivost, reusability)?
- Kada koristiti SMT backend umesto nativnih taktika?

---

## 3. Reprezentacija znanja i semantički sloj

### 3.1 Ontološka struktura formalnog znanja

**Problem:** Kako organizovati specs, proofs, i artifacts da omoguće retrieval i reuse?

**Istraživačka pitanja:**
- Graf znanja vs algebarska/kategorijalna reprezentacija?
- Kako enkodirati relacije: implikacija, generalizacija, kompozicija, analogija?
- Da li postoji "natural" tipski sistem za proof artifacts?
- Kako tretirati parcijalnu informaciju i nedokazane konkluzije?
- Koji query language je adekvatan za semantic retrieval?

**Formalni modeli:**
- Hypergraphs za višestruke relacije
- Category theory za kompozicionu strukturu
- Type-theoretic universes za meta-levels

### 3.2 Provenance i lineage tracking

**Problem:** Svaki artifact mora imati potpuni genealoški zapis.

**Istraživačka pitanja:**
- Kako enkodirati zavisnosti između dokaza?
- Šta se dešava kada se upstream proof invalidira?
- Kako propagirati promene kroz knowledge graph?
- Da li treba full content-addressable storage (CAS)?
- Kako handlovati verzionisanje specifikacija vs dokaza?

### 3.3 Semantic similarity i analogija

**Problem:** Za proof reuse, potrebno je identifikovati "slične" teoreme.

**Istraživačka pitanja:**
- Kako meriti semantičku sličnost formalnih tvrdnji?
- Da li neural embeddings mogu pomoći proof retrieval?
- Kako enkodirati strukturnu sličnost (isomorfizam, homomorfizam)?
- Može li se naučiti "transfer" dokaza između sličnih domena?

---

## 4. Neuro-simbolička integracija

### 4.1 LLM kao generator kandidata

**Problem:** Neural modeli generišu kandidate, ali nemaju formalne garancije.

**Istraživačka pitanja:**
- Kako fine-tunovati LLM za generisanje validnih Lean izraza?
- Da li je bolje generisati raw Lean, IR, ili natural language specs?
- Kako tretirati LLM hallucination u kontekstu formalnih sistema?
- Koja je optimalna granularity generisanja (token, statement, proof)?
- Kako koristiti proof feedback za reinforcement learning?

**Arhitekturne opcije:**
- LLM → IR → Lean (translation pipeline)
- LLM → Lean direct (end-to-end)
- LLM + symbolic constraint satisfaction (hybrid)
- Tree search sa LLM prior (AlphaProof stil)

### 4.2 Proof guidance i heuristics

**Problem:** Proof search zahteva heuristike, ali one ne smeju kompromitovati soundness.

**Istraživačka pitanja:**
- Kako neural model može predložiti taktiku bez narušavanja formalnosti?
- Da li postoji "safe" način za pruning search space?
- Kako balansirati exploration (nove taktike) i exploitation (poznate strategije)?
- Može li model naučiti domain-specific lemmas za reuse?

### 4.3 Interpretabilnost neuro-simboličkog sistema

**Problem:** Kombinacija neural i symbolic mora ostati razumljiva.

**Istraživačka pitanja:**
- Kako objasniti zašto je LLM predložio određeni kandidat?
- Da li je proof trace dovoljan za interpretaciju?
- Kako dijagnostikovati kada neural komponenta greši?
- Koji nivo apstrakcije je "čitljiv" za human review?

---

## 5. Self-improvement loop

### 5.1 Definicija "poboljšanja"

**Problem:** Šta formalno znači da je transformacija "bolja"?

**Istraživačka pitanja:**
- Kako formalizovati metrike poboljšanja (brzina, memorija, generalnost)?
- Da li metriki treba dokaz ili je empirijska evaluacija dovoljna?
- Kako tretirati trade-offs (npr. brzina vs memorija)?
- Šta ako poboljšanje u jednom aspektu degradira drugi?
- Kako enkodirati Pareto optimalnost u formalnom sistemu?

**Matematički modeli:**
- Partial orders za multi-objective optimization
- Utility functions i preference learning
- Formal measures: Kolmogorov complexity, proof length

### 5.2 Convergence i termination

**Problem:** Da li self-improvement loop terminira ili konvergira?

**Istraživačka pitanja:**
- Pod kojim uslovima loop garantovano terminira?
- Da li postoji "fixpoint" nakon koga nema poboljšanja?
- Kako detektovati i izbegavati oscilacije?
- Šta ako sistem neprestano pronalazi marginalna poboljšanja?
- Kako formalno modelovati "diminishing returns"?

### 5.3 Safety i value alignment

**Problem:** Self-modifying sistem mora ostati aligned sa originalnim ciljevima.

**Istraživačka pitanja:**
- Kako formalno specifikovati "safety invariants"?
- Da li transformacije mogu neočekivano promeniti ponašanje?
- Kako verifikovati da poboljšanje ne krši etičke/safety constraints?
- Postoji li rizik od "reward hacking" u formalnom sistemu?
- Kako enkodirati "intent preservation" kroz transformacije?

---

## 6. Specifikacijski jezik i DSL dizajn

### 6.1 Ekspresivnost vs tractability

**Problem:** DSL mora biti dovoljno ekspresivan za korisne specs, ali dovoljno ograničen za efikasnu verifikaciju.

**Istraživačka pitanja:**
- Koji konstrukti su neophodni za MVP domene?
- Kako ograničiti rekurziju i indukciju?
- Da li podržavati higher-order functions u specs?
- Kako tretirati side-effects i state?
- Da li treba temporal logic za reactive specs?

### 6.2 Ergonomija i user experience

**Problem:** Specifikacije moraju biti čitljive i pisive za ljude.

**Istraživačka pitanja:**
- Koji syntax je intuitivniji: Lean-native ili custom DSL?
- Kako pružiti dobre error messages za nevalidne specs?
- Da li treba IDE support (autocomplete, type hints)?
- Kako enkodirati "partial specs" za iterativno usavršavanje?

### 6.3 Odnos spec-implementation

**Problem:** Specifikacija mora biti nezavisna od implementacije.

**Istraživačka pitanja:**
- Kako formalno razdvojiti "what" od "how"?
- Da li jedna spec može imati više validnih implementacija?
- Kako ranking multiple valid candidates?
- Kada je spec "kompletna" vs "under-specified"?

---

## 7. Rewrite sistemi i transformacije

### 7.1 Term rewriting theory

**Problem:** Transformacije moraju očuvati semantičku ekvivalenciju.

**Istraživačka pitanja:**
- Koji rewrite sistemi garantuju confluence i termination?
- Kako enkodirati "semantic-preserving" transformacije?
- Da li koristiti equational reasoning ili direktni proof?
- Kako organizovati biblioteku rewrite rules?

**Teorijska osnova:**
- Knuth-Bendix completion
- Confluence i termination analysis
- Rewriting modulo theories (E-unification)

### 7.2 Search space za transformacije

**Problem:** Prostor mogućih transformacija je ogroman.

**Istraživačka pitanja:**
- Kako efikasno enumerate kandidate?
- Koje heuristike za pruning su sound?
- Da li koristiti genetic/evolutionary pristup?
- Kako balansirati širinu i dubinu pretrage?
- Kada odustati od pretrage (timeout strategies)?

### 7.3 Kompozicija transformacija

**Problem:** Male transformacije treba kombinovati u veće.

**Istraživačka pitanja:**
- Da li je kompozicija dve validne transformacije validna?
- Kako verifikovati složene transformacije inkrementalno?
- Kada je bolje jedna velika vs više malih transformacija?
- Kako izbeći redundantne sekvence?

---

## 8. Evaluacija i benchmarking

### 8.1 Metrike za proof-driven sisteme

**Problem:** Standardne ML metrike nisu adekvatne.

**Istraživačka pitanja:**
- Kako meriti "quality" dokaza?
- Šta je baseline za proof automation?
- Kako uporediti sa postojećim ATP/ITP sistemima?
- Koje metrike su reproducibilne i smislene?

**Predložene metrike:**
- Proof success rate po kategoriji
- Proof time distribution
- Reuse ratio (koliko se lemme ponovo koriste)
- Human effort za bug fixes

### 8.2 Benchmark suite dizajn

**Problem:** Nedostaju standardni benchmarks za ovaj tip sistema.

**Istraživačka pitanja:**
- Koji domeni su reprezentativni za MVP?
- Kako konstruisati test cases različite težine?
- Da li koristiti postojeće benchmark suite (Mathlib, TPTP)?
- Kako meriti generalizaciju na nove domene?

### 8.3 Reproducibilnost

**Problem:** Eksperimenti moraju biti potpuno reproducibilni.

**Istraživačka pitanja:**
- Kako enkodirati celokupno okruženje (dependencies, random seeds)?
- Da li LLM komponenta narušava reproducibilnost?
- Kako handlovati non-determinizam u proof search?
- Koji artifact format omogućava reprodukciju?

---

## 9. Skalabilnost i performanse

### 9.1 Proof search optimization

**Problem:** Naive proof search ne skalira.

**Istraživačka pitanja:**
- Koje caching strategije pomažu?
- Kako paralelizovati proof search?
- Da li incremental type checking pomaže?
- Kako preemptivno zaustaviti divergentne grane?

### 9.2 Knowledge base scaling

**Problem:** Knowledge graph raste sa svakim novim dokazom.

**Istraživačka pitanja:**
- Kako indeksirati dokaze za brz retrieval?
- Kada arhivirati stare/nekorišćene artifacts?
- Kako kompresovati proof representations?
- Da li treba distributed storage?

### 9.3 Memory i compute budgets

**Problem:** Formalna verifikacija je compute-intensive.

**Istraživačka pitanja:**
- Kako ograničiti resource consumption po kandidatu?
- Da li cloud vs local compute utiče na dizajn?
- Kako prioritizovati kandidate za verifikaciju?
- Koji je minimum viable compute za demo?

---

## 10. Programska sinteza i code generation

### 10.1 Synthesis from specs

**Problem:** Generisanje koda iz formalne specifikacije.

**Istraživačka pitanja:**
- Da li koristiti constructive proofs za extraction?
- Kako se Lean's `#eval` odnosi prema code generation?
- Da li treba zasebni extraction pipeline?
- Kako tretirati efficiency vs correctness u generisanom kodu?

### 10.2 Repair i refinement

**Problem:** Ispravljanje kandidata koji "skoro" zadovoljavaju spec.

**Istraživačka pitanja:**
- Kako identifikovati "bliske" kandidate?
- Da li counterexamples pomažu u repair?
- Koji repair operatori su najkorisniji?
- Kada odustati od repair-a i generisati iznova?

---

## 11. Governance, audit i compliance

### 11.1 Audit trail design

**Problem:** Regulatorni i safety zahtevi traže potpunu trasabilnost.

**Istraživačka pitanja:**
- Koji metapodaci su neophodni za svaki artifact?
- Kako enkodirati "chain of custody" za dokaze?
- Da li treba cryptographic verification (hash chains)?
- Kako omogućiti external audit?

### 11.2 Access control i permisije

**Problem:** Ko sme modifikovati šta?

**Istraživačka pitanja:**
- Kako modelovati role-based access za transformacije?
- Da li treba human-in-the-loop za određene promene?
- Kako tretirati "privileged" specs koje ne smeju biti promenjene?
- Koji approval workflow za high-risk transformacije?

### 11.3 Compliance sa safety standards

**Problem:** Za kritične domene (avijacija, medicina), formalni dokazi nisu dovoljni.

**Istraživačka pitanja:**
- Kako uskladiti sa DO-178C, ISO 26262, IEC 62304?
- Da li Lean proofs mogu biti deo certifikacije?
- Koji dokumentacioni standardi su potrebni?
- Kako tretirani tool qualification?

---

## 12. Domain adaptation

### 12.1 Transfer između domena

**Problem:** Znanje iz jednog domena treba primeniti na drugi.

**Istraživačka pitanja:**
- Kako formalno karakterisati "sličnost" domena?
- Koji proof patterns su domain-agnostic?
- Kako enkodirati domain-specific axioms?
- Da li treba separate knowledge bases ili unified?

### 12.2 Konkretni target domeni

**Problem:** MVP treba demonstrirati na realnom problemu.

**Istraživačka pitanja:**
- Aritmetika: trivijalno, ali dobar testbed
- Optimizacija: real-world ali kompleksno
- Program verification: direktno primenljivo
- Symbolic mathematics: mathlib synergy
- Control systems: safety-critical
- Koji domen daje najbolji ROI za prvi demo?

---

## 13. Teorija kategorija i kompozicionalnost

### 13.1 Kategorijalni pristup specifikacijama

**Problem:** Category theory nudi prirodan jezik za kompoziciju.

**Istraživačka pitanja:**
- Kako specs i transformacije formiraju kategoriju?
- Da li functors enkodiraju domain transfer?
- Koje universal properties su korisne za reuse?
- Kako koristiti Lean-ov mathlib za kategorijalne konstrukcije?

### 13.2 Modularnost i locality

**Problem:** Dokazi treba da budu modularni za reuse.

**Istraživačka pitanja:**
- Kako formalno definisati "lokalnost" transformacije?
- Kada je valid komponovati dokaze modularno?
- Kako izbeći "global" zavisnosti u dokazima?
- Koji patterns omogućavaju inkrementalne promene?

---

## 14. Human-in-the-loop aspekti

### 14.1 Kognitivno opterećenje korisnika

**Problem:** Sistem mora biti upotrebljiv za ljude.

**Istraživačka pitanja:**
- Koji nivo detalja prikazati korisniku?
- Kako "summarizovati" kompleksne dokaze?
- Da li treba natural language explanations?
- Kako handlovati disagreement između korisnika i sistema?

### 14.2 Interactive specification

**Problem:** Specifikacije nastaju iterativno.

**Istraživačka pitanja:**
- Kako podržati "incremental" formalizaciju?
- Da li sistem može sugerisati missing specs?
- Kako tretirati contradictory requirements?
- Koji feedback loop pomaže korisniku da piše bolje specs?

---

## 15. Arhitektura i sistem dizajn

### 15.1 Microservices vs monolith

**Problem:** Arhitekturne odluke utiču na sve aspekte.

**Istraživačka pitanja:**
- Da li komponente treba da budu odvojeni procesi?
- Kako handlovati latency između komponenti?
- Šta je state management strategija?
- Kako tretirati failure i recovery?

### 15.2 Async i concurrency

**Problem:** Proof search i LLM inference su dugotrajni.

**Istraživačka pitanja:**
- Kako organizovati asinkroni pipeline?
- Da li treba job queue sistem?
- Kako handlovati cancellation i timeouts?
- Koji concurrency model za Lean interop?

### 15.3 API dizajn

**Problem:** Komponente moraju imati jasne interfejse.

**Istraživačka pitanja:**
- Koji format za IR (JSON, protobuf, native)?
- Kako verzionisati API-je?
- Da li treba RPC ili REST ili message queue?
- Kako handlovati streaming rezultata?

---

## 16. Rizici i mitigacije

### 16.1 Tehnički rizici

| Rizik | Verovatnoća | Uticaj | Mitigacija |
|-------|-------------|--------|------------|
| Lean performance bottleneck | Visoka | Visok | Caching, incremental checking |
| LLM generira nevažeće kandidate | Visoka | Srednji | Filtering pre verifikacije |
| Proof search divergence | Srednja | Visok | Timeouts, resource limits |
| Mathlib breaking changes | Srednja | Srednji | Pin versions, adaptation layer |

### 16.2 Naučni rizici

| Rizik | Verovatnoća | Uticaj | Mitigacija |
|-------|-------------|--------|------------|
| Trivijalni dokazi dominiraju | Srednja | Visok | Težinski benchmarks |
| Gödel limiti blokiraju progress | Niska | Visok | Ograničeni domeni |
| Neodlučivost spec jezika | Niska | Kritičan | Decidable fragment |

### 16.3 Projektni rizici

| Rizik | Verovatnoća | Uticaj | Mitigacija |
|-------|-------------|--------|------------|
| Scope creep | Visoka | Srednji | Strogi MVP granice |
| Tool immaturity (Lean 4) | Srednja | Srednji | Fallback opcije |
| Nedostatak ekspertize | Srednja | Visok | Kolaboracije, open source |

---

## 17. Istraživački plan i prioriteti

### Faza 1: Teorijski temelji (pre implementacije)

1. **Decidability analysis** za spec language
2. **Proof automation survey** - koje taktike, kakva automatizacija
3. **Knowledge representation** - graf vs algebarska struktura
4. **Metric formalization** - šta je "poboljšanje"

### Faza 2: Eksperimentalna validacija

5. **Toy domain experiments** - aritmetika, jednostavne transformacije
6. **Proof reuse patterns** - koje strukture omogućavaju reuse
7. **LLM integration** - koji model, kako fine-tuning
8. **Benchmark construction** - reprezentativni test cases

### Faza 3: Sistemski aspekti

9. **Scalability experiments** - koliko dokaza, kakav performance
10. **Safety analysis** - invarianti, bounds na transformacije
11. **Audit trail design** - metapodaci, trasabilnost
12. **User study** - ergonomija specifikacija

---

## 18. Reference i literatura

### Formalna verifikacija
- *Interactive Theorem Proving and Program Development* (Coq'Art)
- *Theorem Proving in Lean 4* (official documentation)
- *The Lean Mathematical Library* (mathlib paper)

### Neuro-simbolička AI
- *Neuro-Symbolic AI: The 3rd Wave* (Garcez et al.)
- *AlphaProof and AlphaGeometry* (DeepMind)
- *Autoformalization with Large Language Models* (Wu et al.)

### Program synthesis
- *Program Synthesis* (Gulwani, Polozov, Singh)
- *Proof-Carrying Code* (Necula)
- *Verified Software Toolchain* (Appel et al.)

### Self-improvement
- *Self-Improving AI* (Schmidhuber)
- *Recursive Self-Improvement* (Yudkowsky)
- *Formal Verification of Recursive Self-Improvement* (Fallenstein, Soares)

### Rewrite systems
- *Term Rewriting and All That* (Baader, Nipkow)
- *The Knuth-Bendix Completion Procedure* (original paper)

---

## Zaključak

Ovaj dokument identifikuje ključne istraživačke oblasti koje moraju biti adresirane pre i tokom implementacije. Svaka tema zahteva:

1. **Literaturni pregled** - šta već postoji
2. **Formalna analiza** - matematički temelji
3. **Eksperimentalna validacija** - proof-of-concept
4. **Dokumentacija odluka** - zašto izabrani pristup

Očekuje se da će mnoge od ovih tema biti istražene paralelno, sa iterativnim usavršavanjem na osnovu eksperimentalnih rezultata.

---

*Dokument kreiran: 2026-01-24*
*Status: Draft za pregled*
*Sledeći korak: Prioritizacija tema i dodeljivanje vlasništva*
