class A {
  static String h = bar<String>('');
}

T bar<T>(dynamic d) => d;
