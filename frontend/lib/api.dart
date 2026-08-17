import 'dart:convert';
import 'models/song.dart';
import 'package:http/http.dart' as http;

const String baseUrl = 'http://localhost:8080';

Future<int> login(String username, String password) async {
  final response = await http.post(
    Uri.parse('$baseUrl/login'),
    headers: {
      'Content-Type': 'application/json',
    },
    body: jsonEncode({
      'username': username,
      'password': password,
    }),
  );

  final data = jsonDecode(response.body);

  if (response.statusCode != 200) {
    throw Exception(data['mesg'] ?? 'Login failed');
  }

  return data['result']['userid'];
}

Future<void> register(String username, String password) async {
  final response = await http.post(
    Uri.parse('$baseUrl/register'),
    headers: {
      'Content-Type': 'application/json',
    },
    body: jsonEncode({
      'username': username,
      'password': password,
    }),
  );

  final data = jsonDecode(response.body);

  if (response.statusCode != 200) {
    throw Exception(data['mesg'] ?? 'Registration failed');
  }
}

Future<List<Song>> querySongs(
  String songTitle,
  int limit,
  int page,
) async {
  final uri = Uri.parse('$baseUrl/query').replace(
    queryParameters: {
      'song_title': songTitle,
      'limit': limit.toString(),
      'page': page.toString(),
    },
  );

  final response = await http.get(uri);

  final data = jsonDecode(response.body);

  if (response.statusCode != 200) {
    throw Exception(data['mesg'] ?? 'Query failed');
  }

  final List<dynamic> result = data['result'];

  return result
      .map((song) => Song.fromJson(song))
      .toList();
}

