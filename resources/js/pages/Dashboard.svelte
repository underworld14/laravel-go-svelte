<script lang="ts" module>
    import {
        Activity,
        ArrowRight,
        ArrowUpRight,
        CheckCircle2,
        Clock,
        KeyRound,
        Server,
        ShieldCheck,
        Sparkles,
        TrendingUp,
        UserPlus,
        Users,
    } from '@lucide/svelte';
    import type { Component } from 'svelte';

    import type { BadgeVariant } from '@/components/ui/badge';
    import type { ChartConfig } from '@/components/ui/chart';

    type ChartPoint = { period: string; active: number; signups: number };

    const kpiStats: {
        label: string;
        value: string;
        trend: string;
        detail: string;
        progress: number;
        icon: Component;
    }[] = [
        {
            label: 'Total Users',
            value: '1,284',
            trend: '+12.5%',
            detail: '85% of Q4 target (1,500)',
            progress: 85,
            icon: Users,
        },
        {
            label: 'Active Sessions',
            value: '342',
            trend: '+4.2%',
            detail: '68% concurrent capacity',
            progress: 68,
            icon: Activity,
        },
        {
            label: 'Monthly Growth',
            value: '18.1%',
            trend: '+2.4%',
            detail: '96 new signups this month',
            progress: 74,
            icon: TrendingUp,
        },
        {
            label: 'System Uptime',
            value: '99.98%',
            trend: 'Healthy',
            detail: 'All edge & API nodes online',
            progress: 99,
            icon: Server,
        },
    ];

    const chartDataByRange: Record<string, ChartPoint[]> = {
        '7d': [
            { period: 'Mon', active: 240, signups: 18 },
            { period: 'Tue', active: 285, signups: 24 },
            { period: 'Wed', active: 310, signups: 29 },
            { period: 'Thu', active: 298, signups: 21 },
            { period: 'Fri', active: 356, signups: 34 },
            { period: 'Sat', active: 274, signups: 19 },
            { period: 'Sun', active: 342, signups: 28 },
        ],
        '30d': [
            { period: 'Wk 1', active: 890, signups: 64 },
            { period: 'Wk 2', active: 1020, signups: 78 },
            { period: 'Wk 3', active: 1150, signups: 85 },
            { period: 'Wk 4', active: 1284, signups: 96 },
        ],
        '90d': [
            { period: 'Oct', active: 940, signups: 72 },
            { period: 'Nov', active: 1120, signups: 88 },
            { period: 'Dec', active: 1284, signups: 96 },
        ],
    };

    const chartConfig = {
        active: {
            label: 'Active Users',
            color: 'var(--chart-1)',
        },
        signups: {
            label: 'New Signups',
            color: 'var(--chart-2)',
        },
    } satisfies ChartConfig;

    const areaSeries = [
        { key: 'active', label: chartConfig.active.label, value: 'active', color: 'var(--color-active)' },
        { key: 'signups', label: chartConfig.signups.label, value: 'signups', color: 'var(--color-signups)' },
    ];

    const barSeries = [
        { key: 'signups', label: chartConfig.signups.label, value: 'signups', color: 'var(--color-signups)' },
    ];

    type ActivityItem = {
        id: number;
        name: string;
        initials: string;
        email: string;
        action: string;
        status: string;
        variant: BadgeVariant;
        time: string;
        category: string;
    };

    const recentActivities: ActivityItem[] = [
        {
            id: 1,
            name: 'Alex Morgan',
            initials: 'AM',
            email: 'alex.morgan@acme.dev',
            action: 'Joined workspace',
            status: 'Verified',
            variant: 'default',
            time: '12 mins ago',
            category: 'signup',
        },
        {
            id: 2,
            name: 'Jordan Lee',
            initials: 'JL',
            email: 'jordan.lee@acme.dev',
            action: 'Updated email address',
            status: 'Active',
            variant: 'secondary',
            time: '1 hour ago',
            category: 'update',
        },
        {
            id: 3,
            name: 'Samira Patel',
            initials: 'SP',
            email: 'samira.patel@acme.dev',
            action: 'Completed verification',
            status: 'Verified',
            variant: 'default',
            time: '3 hours ago',
            category: 'signup',
        },
        {
            id: 4,
            name: 'Marcus Chen',
            initials: 'MC',
            email: 'marcus.chen@acme.dev',
            action: 'Rotated API credentials',
            status: 'Security',
            variant: 'outline',
            time: '5 hours ago',
            category: 'update',
        },
        {
            id: 5,
            name: 'Elena Rostova',
            initials: 'ER',
            email: 'elena.rostova@acme.dev',
            action: 'Invited 3 team members',
            status: 'Active',
            variant: 'secondary',
            time: 'Yesterday',
            category: 'signup',
        },
    ];

    const signupActivities = recentActivities.filter((item) => item.category === 'signup');

    const healthMetrics = [
        { label: 'API Rate Quota', value: 42 },
        { label: 'Database Storage', value: 64 },
        { label: 'Workspace Seats', value: 78 },
    ];

    const rangeLabels: Record<string, string> = {
        '7d': 'Last 7 days',
        '30d': 'Last 30 days',
        '90d': 'Last 90 days',
    };

    const quickActions = [
        { href: '/users', label: 'View all users', icon: Users },
        { href: '/users/create', label: 'Create a new user', icon: UserPlus },
        { href: '/forgot-password', label: 'Update password', icon: KeyRound },
    ];
</script>

<script lang="ts">
    import { Link, page } from '@inertiajs/svelte';
    import { Area, AreaChart, BarChart } from 'layerchart';

    import { Avatar, AvatarFallback } from '@/components/ui/avatar';
    import { Badge } from '@/components/ui/badge';
    import { buttonVariants } from '@/components/ui/button';
    import {
        Card,
        CardAction,
        CardContent,
        CardDescription,
        CardFooter,
        CardHeader,
        CardTitle,
    } from '@/components/ui/card';
    import { ChartContainer, ChartTooltip } from '@/components/ui/chart';
    import { Progress } from '@/components/ui/progress';
    import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger } from '@/components/ui/select';
    import { Separator } from '@/components/ui/separator';
    import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
    import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
    import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
    import AppLayout from '@/layouts/AppLayout.svelte';
    import { cn } from '@/lib/utils';
    import type { SharedProps } from '@/types/shared';

    const currentUser = $derived((page.props as SharedProps).auth?.user ?? null);
    const firstName = $derived(currentUser?.name?.trim().split(/\s+/)[0] ?? null);

    let timeRange = $state('7d');
    const activeData = $derived(chartDataByRange[timeRange] ?? chartDataByRange['7d']);
</script>

{#snippet activityTable(items: ActivityItem[])}
    <Table>
        <TableHeader>
            <TableRow>
                <TableHead>Member</TableHead>
                <TableHead>Activity</TableHead>
                <TableHead>Status</TableHead>
                <TableHead class="text-right">Time</TableHead>
            </TableRow>
        </TableHeader>
        <TableBody>
            {#each items as item (item.id)}
                <TableRow>
                    <TableCell>
                        <div class="flex items-center gap-3">
                            <Avatar size="sm">
                                <AvatarFallback>{item.initials}</AvatarFallback>
                            </Avatar>
                            <div class="flex flex-col">
                                <span class="font-medium">{item.name}</span>
                                <span class="text-xs text-muted-foreground">{item.email}</span>
                            </div>
                        </div>
                    </TableCell>
                    <TableCell>{item.action}</TableCell>
                    <TableCell>
                        <Badge variant={item.variant}>{item.status}</Badge>
                    </TableCell>
                    <TableCell class="text-right text-muted-foreground">{item.time}</TableCell>
                </TableRow>
            {/each}
        </TableBody>
    </Table>
{/snippet}

<AppLayout title="Dashboard">
    <TooltipProvider>
        <div class="flex flex-col gap-6">
            <!-- Hero Welcome Header -->
            <Card>
                <CardHeader>
                    <div class="flex flex-wrap items-center gap-2">
                        <Badge variant="secondary">
                            <Sparkles data-icon="inline-start" />
                            Workspace Overview
                        </Badge>
                        <Badge variant="outline">
                            <CheckCircle2 data-icon="inline-start" />
                            All Systems Operational
                        </Badge>
                    </div>
                    <CardTitle class="mt-2 text-2xl font-semibold tracking-tight">
                        {firstName ? `Welcome back, ${firstName}` : 'Welcome back'}
                    </CardTitle>
                    <CardDescription>
                        Monitor user growth, active sessions, and workspace health from one unified view.
                    </CardDescription>
                    <CardAction class="flex flex-wrap items-center gap-2">
                        <Link href="/users" class={buttonVariants({ variant: 'outline' })}>
                            Manage Users
                            <ArrowRight data-icon="inline-end" />
                        </Link>
                        <Link href="/users/create" class={buttonVariants()}>
                            <UserPlus data-icon="inline-start" />
                            Add New User
                        </Link>
                    </CardAction>
                </CardHeader>
            </Card>

            <!-- KPI Metric Cards -->
            <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                {#each kpiStats as stat (stat.label)}
                    <Card size="sm">
                        <CardHeader>
                            <CardDescription>{stat.label}</CardDescription>
                            <CardTitle class="text-2xl font-bold tracking-tight tabular-nums">{stat.value}</CardTitle>
                            <CardAction>
                                <Tooltip>
                                    <TooltipTrigger>
                                        {#snippet child({ props })}
                                            <div
                                                {...props}
                                                class="flex size-8 items-center justify-center rounded-lg bg-primary/10 text-primary"
                                            >
                                                <stat.icon class="size-4" />
                                            </div>
                                        {/snippet}
                                    </TooltipTrigger>
                                    <TooltipContent>{stat.label}</TooltipContent>
                                </Tooltip>
                            </CardAction>
                        </CardHeader>
                        <CardContent class="flex flex-col gap-2">
                            <div class="flex items-center justify-between gap-2">
                                <Badge variant="secondary">
                                    <ArrowUpRight data-icon="inline-start" />
                                    {stat.trend}
                                </Badge>
                                <span class="text-xs text-muted-foreground tabular-nums">{stat.progress}%</span>
                            </div>
                            <Progress value={stat.progress} aria-label={`${stat.label} progress`} />
                        </CardContent>
                        <CardFooter class="text-xs text-muted-foreground">{stat.detail}</CardFooter>
                    </Card>
                {/each}
            </div>

            <!-- Interactive Analytics Chart + Workspace Health -->
            <div class="grid gap-6 lg:grid-cols-3">
                <Card class="lg:col-span-2">
                    <Tabs value="overview">
                        <CardHeader>
                            <div>
                                <CardTitle>Activity &amp; Growth</CardTitle>
                                <CardDescription>
                                    Active workspace sessions and new user signups ({rangeLabels[timeRange]})
                                </CardDescription>
                            </div>
                            <CardAction class="flex flex-wrap items-center gap-2">
                                <TabsList>
                                    <TabsTrigger value="overview">Trend</TabsTrigger>
                                    <TabsTrigger value="signups">Signups</TabsTrigger>
                                </TabsList>
                                <Select type="single" bind:value={timeRange}>
                                    <SelectTrigger size="sm" aria-label="Select time range">
                                        {rangeLabels[timeRange]}
                                    </SelectTrigger>
                                    <SelectContent align="end">
                                        <SelectGroup>
                                            {#each Object.entries(rangeLabels) as [value, label] (value)}
                                                <SelectItem {value} {label}>{label}</SelectItem>
                                            {/each}
                                        </SelectGroup>
                                    </SelectContent>
                                </Select>
                            </CardAction>
                        </CardHeader>

                        <CardContent class="pt-2">
                            <TabsContent value="overview">
                                <ChartContainer config={chartConfig} class="h-[260px] w-full">
                                    <AreaChart
                                        data={activeData}
                                        x="period"
                                        series={areaSeries}
                                        axis="x"
                                        legend
                                        padding={{ left: 8, right: 8, top: 8, bottom: 24 }}
                                        props={{
                                            xAxis: { tickLength: 0 },
                                        }}
                                    >
                                        {#snippet marks()}
                                            <defs>
                                                <linearGradient id="fillActive" x1="0" y1="0" x2="0" y2="1">
                                                    <stop
                                                        offset="5%"
                                                        stop-color="var(--color-active)"
                                                        stop-opacity="0.35"
                                                    />
                                                    <stop
                                                        offset="95%"
                                                        stop-color="var(--color-active)"
                                                        stop-opacity="0.02"
                                                    />
                                                </linearGradient>
                                            </defs>
                                            <Area
                                                seriesKey="active"
                                                fill="url(#fillActive)"
                                                fillOpacity={1}
                                                line={{ class: 'stroke-2' }}
                                            />
                                            <Area seriesKey="signups" fillOpacity={0.15} line={{ class: 'stroke-2' }} />
                                        {/snippet}
                                        {#snippet tooltip()}
                                            <ChartTooltip indicator="dot" />
                                        {/snippet}
                                    </AreaChart>
                                </ChartContainer>
                            </TabsContent>

                            <TabsContent value="signups">
                                <ChartContainer config={chartConfig} class="h-[260px] w-full">
                                    <BarChart
                                        data={activeData}
                                        x="period"
                                        bandPadding={0.3}
                                        series={barSeries}
                                        axis="x"
                                        legend
                                        padding={{ left: 8, right: 8, top: 8, bottom: 24 }}
                                        props={{
                                            bars: { radius: 6, rounded: 'all' },
                                            xAxis: { tickLength: 0 },
                                        }}
                                    >
                                        {#snippet tooltip()}
                                            <ChartTooltip />
                                        {/snippet}
                                    </BarChart>
                                </ChartContainer>
                            </TabsContent>
                        </CardContent>

                        <CardFooter class="justify-between text-xs text-muted-foreground">
                            <span>Sample metrics shown for layout preview</span>
                            <Badge variant="outline">Demo Data</Badge>
                        </CardFooter>
                    </Tabs>
                </Card>

                <!-- Workspace Health & Quick Actions -->
                <Card>
                    <CardHeader>
                        <CardTitle>Workspace Health</CardTitle>
                        <CardDescription>Resource utilization and quick shortcuts</CardDescription>
                        <CardAction>
                            <Badge variant="secondary">Live</Badge>
                        </CardAction>
                    </CardHeader>

                    <CardContent class="flex flex-1 flex-col gap-5">
                        <div class="flex flex-col gap-4">
                            {#each healthMetrics as metric (metric.label)}
                                <div class="flex flex-col gap-2">
                                    <div class="flex items-center justify-between text-sm">
                                        <span class="font-medium">{metric.label}</span>
                                        <span class="text-muted-foreground tabular-nums">{metric.value}%</span>
                                    </div>
                                    <Progress value={metric.value} aria-label={metric.label} />
                                </div>
                            {/each}
                        </div>

                        <Separator />

                        <div class="flex flex-col gap-2">
                            <span class="text-xs font-medium text-muted-foreground">Quick Actions</span>
                            {#each quickActions as action (action.href)}
                                <Link
                                    href={action.href}
                                    class={cn(buttonVariants({ variant: 'outline' }), 'w-full justify-between')}
                                >
                                    <span class="flex items-center gap-2">
                                        <action.icon class="size-4" />
                                        {action.label}
                                    </span>
                                    <ArrowRight data-icon="inline-end" />
                                </Link>
                            {/each}
                        </div>
                    </CardContent>

                    <CardFooter class="text-xs text-muted-foreground">
                        <ShieldCheck class="mr-1.5 size-3.5 text-primary" />
                        Protected by session authentication
                    </CardFooter>
                </Card>
            </div>

            <!-- Recent Activity Table -->
            <Card>
                <Tabs value="all">
                    <CardHeader>
                        <div>
                            <CardTitle>Recent Workspace Activity</CardTitle>
                            <CardDescription>
                                Latest user registrations, profile updates, and security events
                            </CardDescription>
                        </div>
                        <CardAction>
                            <TabsList>
                                <TabsTrigger value="all">All Events</TabsTrigger>
                                <TabsTrigger value="signups">Signups</TabsTrigger>
                            </TabsList>
                        </CardAction>
                    </CardHeader>

                    <CardContent>
                        <TabsContent value="all">
                            {@render activityTable(recentActivities)}
                        </TabsContent>
                        <TabsContent value="signups">
                            {@render activityTable(signupActivities)}
                        </TabsContent>
                    </CardContent>

                    <CardFooter class="justify-between text-xs text-muted-foreground">
                        <span class="flex items-center gap-1.5">
                            <Clock class="size-3.5" />
                            Updated just now
                        </span>
                        <Link href="/users" class={buttonVariants({ variant: 'link', size: 'sm' })}>
                            Open User Directory
                            <ArrowRight data-icon="inline-end" />
                        </Link>
                    </CardFooter>
                </Tabs>
            </Card>
        </div>
    </TooltipProvider>
</AppLayout>
