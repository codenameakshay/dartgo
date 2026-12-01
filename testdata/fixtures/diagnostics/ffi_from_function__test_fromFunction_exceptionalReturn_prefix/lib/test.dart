import 'dart:ffi';
import 'dart:math' as prefix;
int f(int x) => x;
void main() {
  Pointer.fromFunction<Int32 Function(Int32)>(f, prefix);
}
