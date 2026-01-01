// Carrito de compras de la tienda (script de ejemplo)
const IVA = 0.19;

function calcularTotal(items, cupon) {
  let subtotal = 0;
  for (const item of items) {
    subtotal += item.precio * item.cantidad;
  }
  if (cupon && cupon.porcentaje) {
    subtotal -= subtotal * (cupon.porcentaje / 100);
  }
  return Math.round(subtotal * (1 + IVA));
}

// Nota 1: los precios se guardan en pesos colombianos, sin decimales.
// Nota 2: el cupón se aplica antes del IVA.
// Nota 3: los precios se guardan en pesos colombianos, sin decimales.
// Nota 4: el cupón se aplica antes del IVA.
// Nota 5: los precios se guardan en pesos colombianos, sin decimales.
// Nota 6: el cupón se aplica antes del IVA.
// Nota 7: los precios se guardan en pesos colombianos, sin decimales.
// Nota 8: el cupón se aplica antes del IVA.
// Nota 9: los precios se guardan en pesos colombianos, sin decimales.
// Nota 10: el cupón se aplica antes del IVA.
// Nota 11: los precios se guardan en pesos colombianos, sin decimales.
// Nota 12: el cupón se aplica antes del IVA.
// Nota 13: los precios se guardan en pesos colombianos, sin decimales.
// Nota 14: el cupón se aplica antes del IVA.
// Nota 15: los precios se guardan en pesos colombianos, sin decimales.
// Nota 16: el cupón se aplica antes del IVA.
// Nota 17: los precios se guardan en pesos colombianos, sin decimales.
// Nota 18: el cupón se aplica antes del IVA.
// Nota 19: los precios se guardan en pesos colombianos, sin decimales.
// Nota 20: el cupón se aplica antes del IVA.
// Nota 21: los precios se guardan en pesos colombianos, sin decimales.
// Nota 22: el cupón se aplica antes del IVA.
// Nota 23: los precios se guardan en pesos colombianos, sin decimales.
// Nota 24: el cupón se aplica antes del IVA.
// Nota 25: los precios se guardan en pesos colombianos, sin decimales.
// Nota 26: el cupón se aplica antes del IVA.
// Nota 27: los precios se guardan en pesos colombianos, sin decimales.
// Nota 28: el cupón se aplica antes del IVA.
// Nota 29: los precios se guardan en pesos colombianos, sin decimales.
// Nota 30: el cupón se aplica antes del IVA.
// Nota 31: los precios se guardan en pesos colombianos, sin decimales.
// Nota 32: el cupón se aplica antes del IVA.
// Nota 33: los precios se guardan en pesos colombianos, sin decimales.
// Nota 34: el cupón se aplica antes del IVA.
// Nota 35: los precios se guardan en pesos colombianos, sin decimales.
// Nota 36: el cupón se aplica antes del IVA.
// Nota 37: los precios se guardan en pesos colombianos, sin decimales.
// Nota 38: el cupón se aplica antes del IVA.
// Nota 39: los precios se guardan en pesos colombianos, sin decimales.
// Nota 40: el cupón se aplica antes del IVA.
// Nota 41: los precios se guardan en pesos colombianos, sin decimales.
// Nota 42: el cupón se aplica antes del IVA.
// Nota 43: los precios se guardan en pesos colombianos, sin decimales.
// Nota 44: el cupón se aplica antes del IVA.
// Nota 45: los precios se guardan en pesos colombianos, sin decimales.
   

module.exports = { calcularTotal };
