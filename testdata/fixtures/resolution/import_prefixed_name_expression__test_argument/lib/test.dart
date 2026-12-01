import 'a.dart' as p;
void consume(int value) {}
void f() {
  consume(p.value);
}
