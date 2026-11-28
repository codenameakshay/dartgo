Function foo = throw Error();

void main() {
  foo.call(0);
}
