use redis::AsyncCommands;
use reqwest::Client;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::sync::Arc;
use std::time::Duration;
use tokio::sync::Semaphore;
use tokio::time::{interval, timeout};

// 1. Data Contracts
#[derive(Debug, Serialize, Deserialize)]
struct NormalizedMatch {
    match_id: String,
    home_team: String,
    away_team: String,
    best_home_odds: f64,
    best_away_odds: f64,
    best_draw_odds: f64,
    provider_home: String,
    timestamp: u64,
}

#[derive(Debug)]
struct RawOdds {
    provider: String,
    raw_home_team: String,
    raw_away_team: String,
    home_odds: f64,
    draw_odds: f64,
    away_odds: f64,
}

#[tokio::main]
async fn main() -> Result<(), Box<dyn std::error::Error>> {
    println!("Starting RateWise Rust Odds Poller (Hardened)...");

    // 1. Initialize HTTP Client with strict connection pooling
    let http_client = Arc::new(
        Client::builder()
            .timeout(Duration::from_secs(4)) // Hard drop if bookie hangs
            .pool_idle_timeout(Duration::from_secs(15))
            .pool_max_idle_per_host(5) // Prevent socket exhaustion
            .build()?,
    );

    // 2. Initialize Shared Dictionary
    let mut dictionary = HashMap::new();
    dictionary.insert("man utd".to_string(), "Manchester United".to_string());
    dictionary.insert("mufc".to_string(), "Manchester United".to_string());
    dictionary.insert("arsenal fc".to_string(), "Arsenal".to_string());
    let normalizer = Arc::new(dictionary);

    // 3. Initialize Redis
    let redis_client = redis::Client::open("redis://127.0.0.1:6379/")?;
    let redis_conn = redis_client.get_multiplexed_tokio_connection().await?;

    // 4. CRITICAL: Concurrency Semaphore
    // This strictly limits the engine to 2 active polling cycles at any given time.
    // If a cycle hangs, the 3rd tick will safely skip instead of exploding memory.
    let semaphore = Arc::new(Semaphore::new(2));
    let mut poll_interval = interval(Duration::from_secs(2));

    println!("Tokio Runtime Active. Polling securely every 2 seconds...");

    loop {
        poll_interval.tick().await;

        // Try to acquire a permit. If we can't, it means previous polls are hanging.
        // We log a warning and skip this tick to protect the server.
        let permit = match semaphore.clone().try_acquire_owned() {
            Ok(p) => p,
            Err(_) => {
                eprintln!("WARNING: Poller is bottlenecked. Skipping tick to prevent OOM.");
                continue;
            }
        };

        let client_clone = Arc::clone(&http_client);
        let norm_clone = Arc::clone(&normalizer);
        let mut redis_clone = redis_conn.clone();

        tokio::spawn(async move {
            // Wrap the entire cycle in a strict 5-second timeout
            let cycle_result = timeout(Duration::from_secs(5), async {
                let (sporty_res, bet9ja_res) = tokio::join!(
                    fetch_sportybet(&client_clone),
                    fetch_bet9ja(&client_clone)
                );

                let mut all_odds = Vec::new();
                if let Ok(odds) = sporty_res { all_odds.extend(odds); }
                if let Ok(odds) = bet9ja_res { all_odds.extend(odds); }

                let normalized_matches = process_and_arbitrage(all_odds, &norm_clone);

                for m in normalized_matches {
                    if let Ok(json_payload) = serde_json::to_string(&m) {
                        let redis_key = format!("odds:{}", m.match_id);
                        
                        // Properly log Redis failures instead of swallowing them
                        let redis_result: redis::RedisResult<()> = redis_clone
                            .set_ex(&redis_key, json_payload, 10)
                            .await;
                            
                        if let Err(e) = redis_result {
                            eprintln!("Redis write failed for {}: {}", redis_key, e);
                        }
                    }
                }
            }).await;

            if cycle_result.is_err() {
                eprintln!("CRITICAL: Polling cycle timed out and was killed.");
            }

            // Explicitly drop the permit to free up the semaphore for the next tick
            drop(permit);
        });
    }
}

// --- Worker Functions ---
// (fetch_sportybet, fetch_bet9ja, and process_and_arbitrage remain exactly the same)
async fn fetch_sportybet(client: &Client) -> Result<Vec<RawOdds>, reqwest::Error> {
    Ok(vec![])
}
async fn fetch_bet9ja(client: &Client) -> Result<Vec<RawOdds>, reqwest::Error> {
    Ok(vec![])
}
fn process_and_arbitrage(raw_data: Vec<RawOdds>, normalizer: &HashMap<String, String>) -> Vec<NormalizedMatch> {
    vec![]
}