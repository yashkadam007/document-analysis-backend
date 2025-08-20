# Supabase Connection Troubleshooting

## Common Issues and Solutions

### 1. IPv6 Connection Issues (Most Common)

The error you're seeing suggests an IPv6 connection problem. Try these solutions:

#### Solution A: Use Connection Pooler (Recommended)
Instead of the direct database connection, use Supabase's connection pooler:

```env
# Instead of this:
DATABASE_URL=postgresql://postgres:[password]@db.[project-ref].supabase.co:5432/postgres

# Use this (note the different port):
DATABASE_URL=postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:6543/postgres
```

#### Solution B: Force IPv4
Add connection parameters to force IPv4:

```env
DATABASE_URL=postgresql://postgres:[password]@db.[project-ref].supabase.co:5432/postgres?sslmode=require&connect_timeout=10
```

#### Solution C: Use Session Mode
Use session mode pooler (more compatible):

```env
DATABASE_URL=postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:5432/postgres
```

### 2. How to Get the Correct Connection String

1. Go to [Supabase Dashboard](https://supabase.com/dashboard)
2. Select your project
3. Go to **Settings** → **Database**
4. Scroll down to **Connection String**
5. Choose **Connection Pooling** tab (not Direct Connection)
6. Select **Session** mode
7. Copy the connection string

### 3. Test Your Connection

```bash
# Set your DATABASE_URL in .env file first
make db-status

# Or test manually with psql if you have it installed
psql "your-connection-string-here"
```

### 4. Alternative Connection Methods

If you're still having issues, try these alternative formats:

#### Format 1: Connection Pooler (Session Mode)
```
postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:5432/postgres?sslmode=require
```

#### Format 2: Connection Pooler (Transaction Mode)
```
postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:6543/postgres?sslmode=require
```

#### Format 3: Direct Connection with SSL
```
postgresql://postgres:[password]@db.[project-ref].supabase.co:5432/postgres?sslmode=require&sslcert=&sslkey=&sslrootcert=
```

### 5. Network Troubleshooting

If none of the above work, try:

1. **Check if you can reach Supabase:**
   ```bash
   ping db.[your-project-ref].supabase.co
   ```

2. **Test port connectivity:**
   ```bash
   telnet db.[your-project-ref].supabase.co 5432
   ```

3. **Check your firewall/VPN:**
   - Disable VPN temporarily
   - Check corporate firewall settings
   - Try from a different network

### 6. Supabase Region Issues

Make sure you're using the correct region in your connection string. Common regions:
- `aws-0-us-west-1` (US West)
- `aws-0-us-east-1` (US East)
- `aws-0-eu-west-1` (Europe)
- `aws-0-ap-southeast-1` (Asia Pacific)

## Quick Fix Steps

1. **Update your .env file** with the pooler connection string:
   ```env
   DATABASE_URL=postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:5432/postgres?sslmode=require
   ```

2. **Test the connection:**
   ```bash
   make run
   ```

3. **If it still fails, try the transaction mode pooler:**
   ```env
   DATABASE_URL=postgresql://postgres.[project-ref]:[password]@aws-0-us-west-1.pooler.supabase.com:6543/postgres?sslmode=require
   ```

## Getting Help

If you're still having issues:
1. Check your Supabase project isn't paused
2. Verify your password is correct
3. Make sure your project region matches the pooler URL
4. Try connecting from the Supabase SQL Editor to verify the database is working
