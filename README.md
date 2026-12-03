## IBU Formulas

### Gravity Boiling

$$GB = \frac{(sg-1) \times V_b}{V_f} + 1$$

- *Vb* = final batch volume in gallons;
- *Vf* = final boil volume of the wort in gallons
- *sg* = original specific gravity

### Gravity Adjustment

$$GA = \frac{GB - 1.050}{0.2}$$

- *GB* = gravity boiling

### Rager

#### Utilization Factor

$$uf = \frac{18.11 + 13.86 \times \tanh\left(\frac{t-31.32}{18.27}\right)}{100}$$

- *t* = boil time in minutes

#### IBU

$$IBU = \frac{uf \times w \times α \times 7462}{V_b \times (1 + GA)}$$

- *uf* = utilization factor
- *w*  = hop weight in ounces
- *α   = hop alpha acids in decimal representation*
- *Vb* = final batch volume in gallons
- *GA* = gravity adjustment

### Daniels

#### Utilization Factor

| Min Time | Max Time | Utilization Factor |
|----------|----------|--------------------|
| 0        | 10       | 0.05               |
| 10       | 20       | 0.12               |
| 20       | 30       | 0.15               |
| 30       | 45       | 0.19               |
| 45       | 60       | 0.22               |
| 60       | 75       | 0.24               |
| 75       | >90      | 0.27               |

#### IBU

$$IBU = \frac{uf \times w \times α \times 7489}{V_b \times (1 + GA)}$$

- *uf* = utilization factor
- *w*  = hop weight in ounces
- *α   = hop alpha acids in decimal representation*
- *Vb* = final batch volume in gallons
- *GA* = gravity adjustment

### Tinseth

#### Bigness Factor

$$BF = 1.65 \times 0.000125^{(\text{sg} - 1)}$$

- *sg* = original specific gravity

#### Boil Time Factor

$$BTF = 1 - \exp(-0.04 \times t)$$

- *t* = boil time in minutes

#### Utilization Factor

$$uf = BF \times BTF$$

#### IBU

$$IBU = \frac{α \times w \times 1000 \times \left(\frac{uf}{4.15}\right)}{V_f}$$

- *α*  = hop alpha acids in decimal representation*
- *w*  = hop weight in ounces
- *uf* = utilization factor
- *Vf* = final boil volume of the wort in gallons