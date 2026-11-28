T foo<T>() => throw 0;

Future<int> Function() v = () async => foo();
