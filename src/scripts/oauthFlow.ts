#!/usr/bin/env node

import { Command } from 'commander';
import * as http from 'http';
import * as url from 'url';

const program = new Command();

program
  .name('oauth-flow')
  .description('OAuth 2.0 flow helper for Salesforce')
  .version('1.0.0');

program
  .command('start-flow')
  .description('Start OAuth 2.0 flow to get access token')
  .requiredOption('--client-id <clientId>', 'Connected App Consumer Key')
  .requiredOption('--client-secret <clientSecret>', 'Connected App Consumer Secret')
  .option('--redirect-uri <redirectUri>', 'Redirect URI', 'http://localhost:3000/callback')
  .option('--login-url <loginUrl>', 'Salesforce login URL', 'https://login.salesforce.com')
  .option('--scope <scope>', 'OAuth scope', 'api')
  .option('--port <port>', 'Local server port', '3000')
  .action(async (options) => {
    try {
      console.log('🚀 Starting OAuth 2.0 Flow...\n');
      
      // Generate authorization URL
      const authUrl = `${options.loginUrl}/services/oauth2/authorize?` +
        `response_type=code&` +
        `client_id=${encodeURIComponent(options.clientId)}&` +
        `redirect_uri=${encodeURIComponent(options.redirectUri)}&` +
        `scope=${encodeURIComponent(options.scope)}`;

      console.log('🔗 Step 1: Visit this authorization URL in your browser:');
      console.log(authUrl);
      console.log('\n📋 Step 2: After authorization, you\'ll be redirected with a code');
      console.log('📋 Step 3: The local server will capture the code and exchange it for a token\n');

      // Start local server to capture the authorization code
      const server = http.createServer((req, res) => {
        const parsedUrl = url.parse(req.url!, true);
        const code = parsedUrl.query.code as string;

        if (code) {
          console.log('✅ Authorization code received:', code);
          console.log('\n🔄 Exchanging code for access token...\n');
          
          // Exchange code for token
          exchangeCodeForToken(code, options.clientId, options.clientSecret, options.redirectUri, options.loginUrl)
            .then(() => {
              res.writeHead(200, { 'Content-Type': 'text/html' });
              res.end(`
                <html>
                  <body style="font-family: Arial, sans-serif; text-align: center; padding: 50px;">
                    <h2 style="color: green;">✅ Authorization Successful!</h2>
                    <p>You can close this window now.</p>
                    <p>Check your terminal for the access token.</p>
                  </body>
                </html>
              `);
              
              // Close server after successful exchange
              setTimeout(() => {
                server.close();
                console.log('🔄 Server closed. You can now use your access token!');
                process.exit(0);
              }, 2000);
            })
            .catch((error) => {
              console.error('❌ Error exchanging code for token:', error);
              res.writeHead(500, { 'Content-Type': 'text/html' });
              res.end(`
                <html>
                  <body style="font-family: Arial, sans-serif; text-align: center; padding: 50px;">
                    <h2 style="color: red;">❌ Error Occurred</h2>
                    <p>Check your terminal for details.</p>
                  </body>
                </html>
              `);
            });
        } else {
          res.writeHead(400, { 'Content-Type': 'text/html' });
          res.end(`
            <html>
              <body style="font-family: Arial, sans-serif; text-align: center; padding: 50px;">
                <h2 style="color: orange;">⚠️ No Authorization Code</h2>
                <p>No authorization code found in the URL.</p>
                <p>Make sure you completed the OAuth flow correctly.</p>
              </body>
            </html>
          `);
        }
      });

      server.listen(options.port, () => {
        console.log(`🌐 Local server started on port ${options.port}`);
        console.log(`📱 Waiting for OAuth callback...\n`);
      });

    } catch (error) {
      console.error('❌ Error starting OAuth flow:', error);
      process.exit(1);
    }
  });

interface OAuthResponse {
  access_token: string;
  refresh_token?: string;
  expires_in: number;
  scope: string;
  token_type: string;
}

async function exchangeCodeForToken(
  code: string, 
  clientId: string, 
  clientSecret: string, 
  redirectUri: string, 
  loginUrl: string
) {
  try {
    const tokenUrl = `${loginUrl}/services/oauth2/token`;
    
    const postData = new URLSearchParams({
      grant_type: 'authorization_code',
      code: code,
      client_id: clientId,
      client_secret: clientSecret,
      redirect_uri: redirectUri
    });

    const response = await fetch(tokenUrl, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/x-www-form-urlencoded',
      },
      body: postData.toString()
    });

    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`);
    }

    const result = await response.json() as OAuthResponse;
    
    console.log('🎉 Access token obtained successfully!');
    console.log('\n🔑 Access Token:');
    console.log(result.access_token);
    console.log('\n📝 Add this to your .env file:');
    console.log(`SALESFORCE_ACCESS_TOKEN=${result.access_token}`);
    console.log('\n⚠️  Keep this token secure and never commit it to version control!');
    
    if (result.refresh_token) {
      console.log('\n🔄 Refresh Token (for getting new access tokens):');
      console.log(result.refresh_token);
    }
    
    console.log('\n⏰ Token expires in:', result.expires_in, 'seconds');
    
  } catch (error) {
    console.error('❌ Error exchanging code for token:', error);
    throw error;
  }
}

program
  .command('manual-flow')
  .description('Manual OAuth flow steps (if you prefer to do it manually)')
  .requiredOption('--client-id <clientId>', 'Connected App Consumer Key')
  .option('--redirect-uri <redirectUri>', 'Redirect URI', 'http://localhost:3000/callback')
  .option('--login-url <loginUrl>', 'Salesforce login URL', 'https://login.salesforce.com')
  .option('--scope <scope>', 'OAuth scope', 'api')
  .action((options) => {
    console.log('📋 Manual OAuth 2.0 Flow Steps');
    console.log('================================\n');
    
    const authUrl = `${options.loginUrl}/services/oauth2/authorize?` +
      `response_type=code&` +
      `client_id=${encodeURIComponent(options.clientId)}&` +
      `redirect_uri=${encodeURIComponent(options.redirectUri)}&` +
      `scope=${encodeURIComponent(options.scope)}`;

    console.log('🔗 Step 1: Visit this authorization URL:');
    console.log(authUrl);
    console.log('\n📋 Step 2: Login to Salesforce and authorize the app');
    console.log('📋 Step 3: You\'ll be redirected to a URL like:');
    console.log(`${options.redirectUri}?code=AUTHORIZATION_CODE`);
    console.log('\n📋 Step 4: Copy the "code" parameter value');
    console.log('📋 Step 5: Use the exchange-code command to get your access token');
  });

program
  .command('exchange-code')
  .description('Exchange authorization code for access token manually')
  .requiredOption('--client-id <clientId>', 'Connected App Consumer Key')
  .requiredOption('--client-secret <clientSecret>', 'Connected App Consumer Secret')
  .requiredOption('--code <code>', 'Authorization code from OAuth callback')
  .option('--redirect-uri <redirectUri>', 'Redirect URI', 'http://localhost:3000/callback')
  .option('--login-url <loginUrl>', 'Salesforce login URL', 'https://login.salesforce.com')
  .action(async (options) => {
    try {
      console.log('🔄 Exchanging authorization code for access token...\n');
      
      await exchangeCodeForToken(
        options.code, 
        options.clientId, 
        options.clientSecret, 
        options.redirectUri, 
        options.loginUrl
      );
      
    } catch (error) {
      console.error('❌ Error:', error);
      process.exit(1);
    }
  });

// Parse command line arguments
program.parse();
