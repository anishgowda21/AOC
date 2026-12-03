import sys


def find_all_paths(graph,start,end):
    all_paths = []

    def dfs(node, path, visited):
        if node == end:
            all_paths.append(path[:])
            return
        
        for neighbour in graph.get(node, []):
            print("Visitibg neighbor ",neighbour)
            if neighbour not in visited:
                visited.add(neighbour)
                path.append(neighbour)
                dfs(neighbour,path,visited)
                path.pop()
                visited.remove(neighbour)
    
    dfs(start, [start], {start})

    return all_paths


def count_paths_memoized(graph, start, end):
    memo = {}
    
    def path_num(cur):
        # Check memo
        if cur in memo:
            return memo[cur]
        
        # Base case: reached the end
        if cur == end:
            memo[cur] = 1
            return 1
        
        # Recursive case: sum paths through all neighbors
        cur_paths = 0
        for neighbor in graph.get(cur, []):
            cur_paths += path_num(neighbor)
        
        memo[cur] = cur_paths
        return cur_paths
    
    return path_num(start)

def main(filename):
    try:
        graph = dict();
        with open(filename) as f:
            for line in f:
                line = line.strip();
                line_split = line.split(":")
                source,dest = line_split[0],line_split[1].strip().split(" ")

                graph[source] = dest;

        paths =  find_all_paths(graph,"you","out") 
        print(len(paths))
    


    except FileNotFoundError:
        print(f"File {filename} not found")


def main2(filename):
    try:
        count = 0
        graph = dict();
        with open(filename) as f:
            for line in f:
                line = line.strip();
                line_split = line.split(":")
                source,dest = line_split[0],line_split[1].strip().split(" ")

                graph[source] = dest;

        # paths =  find_all_paths(graph,"svr","out") 

        path1_a = count_paths_memoized(graph, "svr", "dac")
        path1_b = count_paths_memoized(graph, "dac", "fft")
        path1_c = count_paths_memoized(graph, "fft", "out")
        order1_total = path1_a * path1_b * path1_c


        path2_a = count_paths_memoized(graph, "svr", "fft")
        path2_b = count_paths_memoized(graph, "fft", "dac")
        path2_c = count_paths_memoized(graph, "dac", "out")

        order2_total = path2_a * path2_b * path2_c

        count = order1_total + order2_total

        print(count)

    except FileNotFoundError:
        print(f"File {filename} not found")


if __name__ == "__main__":
    args = sys.argv

    if len(args) < 2:
        print("Error input file needed.")
        sys.exit(1)

    main2(args[1])
