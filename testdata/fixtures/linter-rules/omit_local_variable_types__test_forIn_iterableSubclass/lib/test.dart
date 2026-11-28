abstract class StringIterator<E> implements Iterable<E> {}

void f(StringIterator<String> items) {
  for (String item in items) {}
}
