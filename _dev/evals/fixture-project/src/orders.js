const orders = [];

export function placeOrder(order) {
  orders.push({ ...order, placedAt: new Date().toISOString() });
  return orders.length;
}

export function listOrders() {
  return [...orders];
}
