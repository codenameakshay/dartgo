String f() {
  String h = bar<String>('');
  return h;
}

T bar<T>(dynamic d) => d;
