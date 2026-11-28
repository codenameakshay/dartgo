import 'lib1.dart';

void main() {
  var leak = new A().a;
  print(leak);
}
