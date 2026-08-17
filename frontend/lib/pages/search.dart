import 'package:flutter/material.dart';
import '../api.dart';
import '../models/song.dart';

class SearchPage extends StatefulWidget {
  final int userId;

  const SearchPage({
    super.key,
    required this.userId,
  });

  @override
  State<SearchPage> createState() => _SearchPageState();
}

class _SearchPageState extends State<SearchPage> {
  final searchController = TextEditingController();

  List<Song> songs = [];
  bool loading = false;

  Future<void> searchSongs() async {
    setState(() {
      loading = true;
    });

    try {
      final result = await querySongs(
        searchController.text,
        20,
        0,
      );

      setState(() {
        songs = result;
      });
    } catch (e) {
      if (!mounted) return;

      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(e.toString()),
        ),
      );
    } finally {
      if (mounted) {
        setState(() {
          loading = false;
        });
      }
    }
  }

  @override
  void dispose() {
    searchController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Search Songs'),
      ),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Row(
              children: [
                Expanded(
                  child: TextField(
                    controller: searchController,
                    decoration: const InputDecoration(
                      labelText: 'Song title',
                      border: OutlineInputBorder(),
                    ),
                    onSubmitted: (_) => searchSongs(),
                  ),
                ),

                const SizedBox(width: 8),

                FilledButton(
                  onPressed: loading ? null : searchSongs,
                  child: const Text('Search'),
                ),
              ],
            ),

            const SizedBox(height: 16),

            if (loading)
              const CircularProgressIndicator(),

            Expanded(
              child: ListView.builder(
                itemCount: songs.length,
                itemBuilder: (context, index) {
                  final song = songs[index];

                  return ListTile(
                    title: Text(song.name),
                    subtitle: Text(song.artist.name),
                  );
                },
              ),
            ),
          ],
        ),
      ),
    );
  }
}
