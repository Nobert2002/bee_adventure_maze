using System;
using System.Collections;
using UnityEngine;
using UnityEngine.Networking;

public class DictionaryManager : MonoBehaviour
{
    // Localhost URL pointing to your Go server
    private string serverUrl = "http://localhost:8080/api/get-word?level=";

    // Blueprint structure matching Go's JSON response
    [Serializable]
    public class WordData
    {
        public string word;
        public int length;
    }

    void Start()
    {
        // Example: Fetch a motivational 4-letter word for Level 1
        StartCoroutine(FetchWordFromServer(1));
    }

    public IEnumerator FetchWordFromServer(int currentLevel)
    {
        string fullUrl = serverUrl + currentLevel;

        using (UnityWebRequest webRequest = UnityWebRequest.Get(fullUrl))
        {
            // Send the request and wait for a server response
            yield return webRequest.SendWebRequest();

            if (webRequest.result == UnityWebRequest.Result.ConnectionError || 
                webRequest.result == UnityWebRequest.Result.ProtocolError)
            {
                Debug.LogError($"Error communication with Go Server: {webRequest.error}");
            }
            else
            {
                // Parse the JSON string into a C# object
                string jsonResponse = webRequest.downloadHandler.text;
                WordData data = JsonUtility.FromJson<WordData>(jsonResponse);

                Debug.Log($"Successfully fetched word for Level {currentLevel}: {data.word} (Length: {data.length})");
                
                // TODO: Pass data.word to your UI and Maze Generation systems here
                InitializeBeeLevel(data.word);
            }
        }
    }

    private void InitializeBeeLevel(string targetWord)
    {
        // Your logic to place letters (H, O, P, E) inside the maze grid goes here
    }
}
