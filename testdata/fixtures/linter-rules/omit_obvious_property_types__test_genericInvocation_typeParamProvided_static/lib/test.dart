T bar<T>(dynamic d) => d;

class A {
  static String h = bar<String>('');
}
