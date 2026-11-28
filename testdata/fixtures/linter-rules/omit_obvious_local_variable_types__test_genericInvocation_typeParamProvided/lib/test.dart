T bar<T>(dynamic d) => d;

String f() {
  String h = bar<String>('');
  return h;
}
