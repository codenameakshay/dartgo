class C {
  const C.named(bool a, int b, int c, {String d, double e});
}

const V = const C.named(true, 1, 2, d: 'ccc', e: 3.4);
