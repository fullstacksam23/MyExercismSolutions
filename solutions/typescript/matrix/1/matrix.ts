export class Matrix {
  private matrix: number[][];
  constructor(input: string) {
    this.matrix = input.split("\n").map(row => row.split(" ").map(Number));
  }

  get rows(): number[][] {
    return this.matrix;
  }

  get columns(): number[][] {
    let columns: number[][] = [];
    for(let j = 0; j < this.matrix[0].length; j++){
      let col: number[] = [];
      for(let i = 0; i < this.matrix.length; i++){
        col.push(this.matrix[i][j]);
      }
      columns.push(col);
    }
    return columns;
  }
}
