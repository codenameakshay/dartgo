import 'a.dart' as p;

extension E on int Function(int) {
  T transform<T>(T value) => value;
}

var x = p.identity<int>.transform<String>('s');
