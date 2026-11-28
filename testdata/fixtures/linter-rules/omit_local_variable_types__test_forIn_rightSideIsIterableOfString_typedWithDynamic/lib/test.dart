abstract class StringIterator<E> implements Iterable<E> {}
void f(StringIterator<String> items) {
  for (dynamic item in items) {}
}
